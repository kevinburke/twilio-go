package twilio

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/kevinburke/rest/v2/resterror"
)

func TestUsageRecordPages(t *testing.T) {
	const path = "/2010-04-01/Accounts/ACsub/Usage/Records/Daily.json"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		user, token, ok := r.BasicAuth()
		if !ok || user != "ACparent" || token != "secret" {
			t.Error("expected parent credentials for subaccount usage")
		}
		switch r.URL.RequestURI() {
		case path + "?Category=calls":
			io.WriteString(w, `{"usage_records":[{"price":"0.01234"}],"next_page_uri":"`+path+`?PageToken=a%2Bb"}`)
		case path + "?PageToken=a%2Bb":
			io.WriteString(w, `{"usage_records":[{"price":"0.025"}],"next_page_uri":null}`)
		default:
			t.Errorf("unexpected request %s", r.URL)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	c := NewClient("ACparent", "secret", server.Client())
	c.Base = server.URL
	c.RequestOnBehalfOf("ACsub")
	iter := c.Usage.Records.Daily.GetPageIterator(url.Values{"Category": {"calls"}})
	for _, price := range []string{"0.01234", "0.025"} {
		page, err := iter.Next(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if len(page.UsageRecords) != 1 || page.UsageRecords[0].Price != price {
			t.Fatalf("expected a page with price %s, got %+v", price, page.UsageRecords)
		}
	}
	if _, err := iter.Next(t.Context()); !errors.Is(err, NoMoreResults) {
		t.Fatalf("expected NoMoreResults, got %v", err)
	}
}

func TestRecordingPayloadRedirect(t *testing.T) {
	const path = "/2010-04-01/Accounts/ACsub/Recordings/RE1/AddOnResults/XR1/Payloads/"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, token, ok := r.BasicAuth(); !ok || user != "ACparent" || token != "secret" {
			t.Error("missing credentials")
		}
		if !strings.HasPrefix(r.UserAgent(), userAgent) {
			t.Errorf("unexpected user agent %q", r.UserAgent())
		}
		switch r.URL.Path {
		case path + "XH1/Data.json":
			w.Header().Set("Location", "/payload?token=abc")
			w.WriteHeader(http.StatusTemporaryRedirect)
		case path + "missing/Data.json":
			w.WriteHeader(http.StatusNotFound)
			w.Write(notFoundResp)
		case path + "empty/Data.json":
			w.WriteHeader(http.StatusTemporaryRedirect)
			io.WriteString(w, `{}`)
		default:
			t.Errorf("unexpected request %s", r.URL)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	httpClient := server.Client()
	c := NewClient("ACparent", "secret", httpClient)
	c.Base = server.URL
	c.RequestOnBehalfOf("ACsub")
	payloads := c.Recordings.AddOnResults("RE1").Payloads("XR1")
	data, err := payloads.GetData(t.Context(), "XH1")
	if err != nil {
		t.Fatal(err)
	}
	if data.RedirectTo != server.URL+"/payload?token=abc" {
		t.Errorf("unexpected redirect %q", data.RedirectTo)
	}
	if httpClient.CheckRedirect != nil {
		t.Error("changed the caller's redirect policy")
	}
	_, err = payloads.GetData(t.Context(), "missing")
	var apiErr *resterror.Error
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusNotFound {
		t.Errorf("expected Twilio 404, got %v", err)
	}
	if _, err := payloads.GetData(t.Context(), "empty"); err == nil {
		t.Error("missing redirect URL should fail")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := payloads.GetData(ctx, "XH1"); !errors.Is(err, context.Canceled) {
		t.Errorf("expected canceled request, got %v", err)
	}
}
