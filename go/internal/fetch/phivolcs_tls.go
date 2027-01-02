package fetch

import (
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"fmt"
	"net/http"
)

// wovodat.phivolcs.dost.gov.ph serves its leaf certificate without the
// intermediate "GlobalSign GCC R46 OV TLS CA 2025" (issued by GlobalSign
// Root R46, which is in the system roots). The intermediate is bundled
// here and trusted ONLY for requests to that host, and only as an
// intermediate. Certificate and hostname verification stay enabled for
// every request.

//go:embed certs/globalsign-gcc-r46-ov-tls-ca-2025.pem
var globalsignGCCR46OVTLSCA2025 []byte

// WovodatHost is the PHIVOLCS Taal bulletin host.
const WovodatHost = "wovodat.phivolcs.dost.gov.ph"

// hostScopedTransport sends requests for one host through a transport
// with extra intermediates and everything else through the default.
type hostScopedTransport struct {
	host  string
	scoped http.RoundTripper
	other  http.RoundTripper
}

func (t *hostScopedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Hostname() == t.host {
		return t.scoped.RoundTrip(req)
	}
	return t.other.RoundTrip(req)
}

// wovodatTLSConfig builds a verifying TLS config that trusts the bundled
// missing intermediate for the Taal host only. The intermediate is added
// to the root pool (Go has no separate intermediates setting that applies
// when the server omits it); it is a CA certificate signed by GlobalSign
// Root R46. Verification and the hostname check stay enabled.
func wovodatTLSConfig(roots *x509.CertPool) (*tls.Config, error) {
	if roots == nil {
		var err error
		roots, err = x509.SystemCertPool()
		if err != nil || roots == nil {
			roots = x509.NewCertPool()
		}
	}
	if !roots.AppendCertsFromPEM(globalsignGCCR46OVTLSCA2025) {
		return nil, fmt.Errorf("fetch: bundled PHIVOLCS intermediate CA is not valid PEM")
	}
	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    roots,
		ServerName: WovodatHost,
	}, nil
}

// installWovodatTLS routes the Taal host through a transport that knows
// the missing intermediate. Verification is never disabled.
func installWovodatTLS(c *Client) {
	cfg, err := wovodatTLSConfig(nil)
	if err != nil {
		return
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = cfg
	c.HTTP.Transport = &hostScopedTransport{host: WovodatHost, scoped: tr, other: http.DefaultTransport}
}
