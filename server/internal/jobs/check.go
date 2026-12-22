package jobs

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

const (
	checkTimeout  = 10 * time.Second
	redirectLimit = 3
	headerLimit   = 64 << 10
	userAgent     = "tsynapse"
)

var (
	errTooManyRedirects = fmt.Errorf("more than %d redirects", redirectLimit)
	errRedirectScheme   = errors.New("redirected to an address that is not http or https")
)

type refusedAddressError struct {
	address netip.Addr
}

func (e refusedAddressError) Error() string {
	return fmt.Sprintf("the address %s is not allowed", e.address)
}

type health struct {
	healthy bool
	message string
}

type checker struct {
	client *http.Client
}

func newChecker(isRefused func(netip.Addr) bool, timeout time.Duration) *checker {
	dialer := &net.Dialer{
		Control: func(_, address string, _ syscall.RawConn) error {
			dialled, err := netip.ParseAddrPort(address)
			if err != nil {
				return fmt.Errorf("read the dialled address: %w", err)
			}
			if isRefused(dialled.Addr()) {
				return refusedAddressError{address: dialled.Addr().WithZone("")}
			}
			return nil
		},
	}
	return &checker{client: &http.Client{
		Timeout:       timeout,
		CheckRedirect: checkRedirect,
		Transport: &http.Transport{
			DialContext:            dialer.DialContext,
			DisableKeepAlives:      true,
			MaxResponseHeaderBytes: headerLimit,
		},
	}}
}

func checkRedirect(request *http.Request, via []*http.Request) error {
	if len(via) > redirectLimit {
		return errTooManyRedirects
	}
	if !isWebScheme(request.URL.Scheme) {
		return errRedirectScheme
	}
	request.Header.Del("Referer")
	return nil
}

func isWebScheme(scheme string) bool {
	return scheme == "http" || scheme == "https"
}

func (c *checker) check(ctx context.Context, address string) health {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return health{message: "the address is not valid"}
	}
	request.Header.Set("User-Agent", userAgent)
	response, err := c.client.Do(request)
	if err != nil {
		return health{message: c.explain(err)}
	}
	_ = response.Body.Close()
	return health{
		healthy: response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices,
		message: strings.TrimSpace(fmt.Sprintf("answered %d %s", response.StatusCode, http.StatusText(response.StatusCode))),
	}
}

func (c *checker) explain(err error) string {
	var failed *url.Error
	if errors.As(err, &failed) {
		err = failed.Err
	}
	var refused refusedAddressError
	var lookup *net.DNSError
	var slow net.Error
	var certificate *tls.CertificateVerificationError
	var connection *net.OpError
	switch {
	case errors.As(err, &refused):
		return refused.Error()
	case errors.Is(err, errTooManyRedirects):
		return errTooManyRedirects.Error()
	case errors.Is(err, errRedirectScheme):
		return errRedirectScheme.Error()
	case errors.As(err, &lookup):
		return "the host name could not be resolved"
	case errors.As(err, &slow) && slow.Timeout():
		return fmt.Sprintf("no answer within %s", c.client.Timeout)
	case errors.As(err, &certificate):
		return explainCertificate(certificate)
	case errors.Is(err, syscall.ECONNREFUSED):
		return "the connection was refused"
	case errors.As(err, &connection):
		return "the connection failed"
	default:
		return "there was no valid HTTP answer"
	}
}

func explainCertificate(err *tls.CertificateVerificationError) string {
	var invalid x509.CertificateInvalidError
	var host x509.HostnameError
	switch {
	case errors.As(err, &invalid) && invalid.Reason == x509.Expired:
		return "the certificate has expired or is not valid yet"
	case errors.As(err, &host):
		return "the certificate is for another host"
	default:
		return "the certificate is not trusted"
	}
}
