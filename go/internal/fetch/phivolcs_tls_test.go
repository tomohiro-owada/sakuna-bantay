package fetch

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"net/http"
	"testing"
)

func TestBundledIntermediate(t *testing.T) {
	blk, _ := pem.Decode(globalsignGCCR46OVTLSCA2025)
	if blk == nil {
		t.Fatal("bundled intermediate is not PEM")
	}
	c, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if !c.IsCA {
		t.Fatal("bundled intermediate is not a CA")
	}
	sum := sha256.Sum256(c.Raw)
	if got := hex.EncodeToString(sum[:]); got != "d160e2de4e56cb10b66c1cb0adcb79cf93c78dcd9db30c2018220262c04063f9" {
		t.Fatalf("fingerprint %s", got)
	}
	cfg, err := wovodatTLSConfig(x509.NewCertPool())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.InsecureSkipVerify {
		t.Fatal("verification must stay enabled")
	}
	if cfg.ServerName != WovodatHost {
		t.Fatalf("ServerName %q", cfg.ServerName)
	}
}

func TestClientScopesTransportToWovodat(t *testing.T) {
	c := New("", "")
	h, ok := c.HTTP.Transport.(*hostScopedTransport)
	if !ok {
		t.Fatalf("transport %T", c.HTTP.Transport)
	}
	if h.host != WovodatHost {
		t.Fatalf("host %q", h.host)
	}
	if h.other != http.DefaultTransport {
		t.Fatal("other hosts must keep the default transport")
	}
	if st := h.scoped.(*http.Transport); st.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("verification must stay enabled")
	}
}
