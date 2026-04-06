package httpclient

// Shared HTTP client factory. Reads TLS_SKIP_VERIFY (or TELEGRAM_TLS_SKIP_VERIFY
// as a backwards-compat alias) to disable cert verification — useful when Docker
// runs behind a corporate TLS-intercepting proxy/VPN.

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"os"
	"strings"
	"time"
)

// New returns an *http.Client with the given timeout and a transport that
// respects the TLS_SKIP_VERIFY environment variable.
func New(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: BuildTransport(),
	}
}

// BuildTransport returns a transport using the system cert pool, or one with
// InsecureSkipVerify=true when TLS_SKIP_VERIFY=true is set.
func BuildTransport() *http.Transport {
	if skipVerify() {
		return &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec
		}
	}
	pool, err := x509.SystemCertPool()
	if err != nil {
		pool = x509.NewCertPool()
	}
	return &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool},
	}
}

func skipVerify() bool {
	for _, key := range []string{"TLS_SKIP_VERIFY", "TELEGRAM_TLS_SKIP_VERIFY"} {
		if strings.ToLower(strings.TrimSpace(os.Getenv(key))) == "true" {
			return true
		}
	}
	return false
}
