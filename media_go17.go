//go:build go1.7

package twilio

import "net/http"

// MediaClient fetches images without following redirects. Its default
// transport requires TLS 1.3 or later for HTTPS requests.
var MediaClient = http.Client{
	Timeout:   defaultTimeout,
	Transport: newTLSTransport(),
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}
