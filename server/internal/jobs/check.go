package jobs

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"
	"time"

	"github.com/xicko/tsynapse/server/internal/webaddress"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	checkTimeout  = 10 * time.Second
	redirectLimit = 3
	userAgent     = "tsynapse"
)

var (
	errTooManyRedirects = errors.New("too many redirects")
	errRedirectScheme   = errors.New("redirected to an address that is not http or https")
)

type health struct {
	healthy bool
	message wording.Text
}

type checker struct {
	client *http.Client
}

func newChecker(isRefused func(netip.Addr) bool, timeout time.Duration) *checker {
	return &checker{client: &http.Client{
		Timeout:       timeout,
		CheckRedirect: checkRedirect,
		Transport:     webaddress.NewTransport(isRefused),
	}}
}

func checkRedirect(request *http.Request, via []*http.Request) error {
	if len(via) > redirectLimit {
		return errTooManyRedirects
	}
	if !webaddress.IsWeb(request.URL.Scheme) {
		return errRedirectScheme
	}
	request.Header.Del("Referer")
	return nil
}

func (c *checker) check(ctx context.Context, address string) health {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return health{message: wording.Say("the address is not valid")}
	}
	request.Header.Set("User-Agent", userAgent)
	response, err := c.client.Do(request)
	if err != nil {
		return health{message: c.explain(err)}
	}
	_ = response.Body.Close()
	return health{
		healthy: response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices,
		message: answered(response.StatusCode),
	}
}

func answered(status int) wording.Text {
	if text := http.StatusText(status); text != "" {
		return wording.Say("answered %d %s", status, text)
	}
	return wording.Say("answered %d", status)
}

func (c *checker) explain(err error) wording.Text {
	if failed, ok := errors.AsType[*url.Error](err); ok {
		err = failed.Err
	}
	var refused webaddress.RefusedError
	var lookup *net.DNSError
	var slow net.Error
	var certificate *tls.CertificateVerificationError
	var connection *net.OpError
	switch {
	case errors.As(err, &refused):
		return wording.Say("the address %s is not allowed", refused.Address)
	case errors.Is(err, errTooManyRedirects):
		return wording.Say("more than %d redirects", redirectLimit)
	case errors.Is(err, errRedirectScheme):
		return wording.Say("redirected to an address that is not http or https")
	case errors.As(err, &lookup):
		return wording.Say("the host name could not be resolved")
	case errors.As(err, &slow) && slow.Timeout():
		return wording.Say("no answer within %s", c.client.Timeout.String())
	case errors.As(err, &certificate):
		return explainCertificate(certificate)
	case errors.Is(err, syscall.ECONNREFUSED):
		return wording.Say("the connection was refused")
	case errors.As(err, &connection):
		return wording.Say("the connection failed")
	default:
		return wording.Say("there was no valid HTTP answer")
	}
}

func explainCertificate(err *tls.CertificateVerificationError) wording.Text {
	var invalid x509.CertificateInvalidError
	var host x509.HostnameError
	switch {
	case errors.As(err, &invalid) && invalid.Reason == x509.Expired:
		return wording.Say("the certificate has expired or is not valid yet")
	case errors.As(err, &host):
		return wording.Say("the certificate is for another host")
	default:
		return wording.Say("the certificate is not trusted")
	}
}
