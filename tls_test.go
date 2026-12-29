package twilio

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testCert(t *testing.T, cn string) *x509.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	c, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestVerifyConnectionDistrust(t *testing.T) {
	leaf := testCert(t, "leaf")
	bad := testCert(t, "bad-intermediate")
	good := testCert(t, "good-intermediate")
	h := sha256.Sum256(bad.RawSubjectPublicKeyInfo)
	key := hex.EncodeToString(h[:])
	distrustedSPKIHashes[key] = struct{}{}
	defer delete(distrustedSPKIHashes, key)

	tests := []struct {
		name    string
		chains  [][]*x509.Certificate
		wantErr bool
	}{
		{"no verified chains", nil, false},
		{"clean chain", [][]*x509.Certificate{{leaf, good}}, false},
		{"distrusted chain", [][]*x509.Certificate{{leaf, bad}}, true},
		{"one clean alternative", [][]*x509.Certificate{{leaf, bad}, {leaf, good}}, false},
	}
	for _, tt := range tests {
		err := verifyConnection(tls.ConnectionState{VerifiedChains: tt.chains})
		if (err != nil) != tt.wantErr {
			t.Errorf("%s: got err %v, wantErr %v", tt.name, err, tt.wantErr)
		}
	}
}

func TestDefaultTransportHasVerifyConnection(t *testing.T) {
	tr := newDefaultTransport()
	if tr.RoundTripper.(*http.Transport).TLSClientConfig.VerifyConnection == nil {
		t.Fatal("missing certificate verification callback")
	}
}

func testTLSHandshake(t *testing.T, client *http.Client, url string) (*tls.ConnectionState, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodHead, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if err := resp.Body.Close(); err != nil {
		t.Fatal(err)
	}
	return resp.TLS, nil
}

func TestClientsTLS12(t *testing.T) {
	s := httptest.NewUnstartedServer(http.NotFoundHandler())
	s.TLS = &tls.Config{MaxVersion: tls.VersionTLS12}
	s.StartTLS()
	defer s.Close()

	for name, client := range map[string]*http.Client{
		"API":        NewClient("", "", nil).Client.Client,
		"TaskRouter": NewTaskRouterClient("", "", nil).Client.Client,
		"Media":      &MediaClient,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := testTLSHandshake(t, client, s.URL)
			if err == nil {
				t.Fatal("connected to a TLS 1.2-only server")
			}
			// The handshake should fail before certificate verification.
			if !strings.Contains(err.Error(), "protocol version not supported") {
				t.Fatalf("expected a protocol version error, got %v", err)
			}
		})
	}

	t.Run("custom", func(t *testing.T) {
		client := NewClient("", "", s.Client()).Client.Client
		cs, err := testTLSHandshake(t, client, s.URL)
		if err != nil {
			t.Fatal(err)
		}
		if cs.Version != tls.VersionTLS12 {
			t.Errorf("custom client negotiated %s, want TLS 1.2", tls.VersionName(cs.Version))
		}
	})
}

func TestDefaultTransportTLS13(t *testing.T) {
	for _, group := range []tls.CurveID{tls.X25519MLKEM768, tls.CurveP384} {
		t.Run(group.String(), func(t *testing.T) {
			s := httptest.NewUnstartedServer(http.NotFoundHandler())
			s.TLS = &tls.Config{
				MinVersion:       tls.VersionTLS13,
				CurvePreferences: []tls.CurveID{group},
			}
			s.StartTLS()
			defer s.Close()

			tr := newTLSTransport()
			defer tr.CloseIdleConnections()
			tr.TLSClientConfig.RootCAs = x509.NewCertPool()
			tr.TLSClientConfig.RootCAs.AddCert(s.Certificate())
			cs, err := testTLSHandshake(t, &http.Client{Transport: tr}, s.URL)
			if err != nil {
				t.Fatal(err)
			}
			if cs.Version != tls.VersionTLS13 || cs.CurveID != group {
				t.Errorf("negotiated %s with %s, want TLS 1.3 with %s",
					tls.VersionName(cs.Version), cs.CurveID, group)
			}
		})
	}
}
