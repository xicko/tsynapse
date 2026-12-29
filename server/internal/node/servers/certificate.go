package servers

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"strings"
)

func certificateMark(shown *x509.Certificate) string {
	parts := make([]string, 0, sha256.Size)
	for _, one := range sha256.Sum256(shown.Raw) {
		parts = append(parts, fmt.Sprintf("%02X", one))
	}
	return strings.Join(parts, ":")
}

func certificatesFor(server Server) *tls.Config {
	settings := &tls.Config{ServerName: server.Host, MinVersion: tls.VersionTLS12, ClientSessionCache: tls.NewLRUClientSessionCache(0)}
	if server.Fingerprint == "" {
		return settings
	}
	settings.InsecureSkipVerify = true
	settings.VerifyConnection = func(state tls.ConnectionState) error {
		if len(state.PeerCertificates) == 0 {
			return ErrUnreachable
		}
		if mark := certificateMark(state.PeerCertificates[0]); mark != server.Fingerprint {
			return &KeyError{Fingerprint: mark, IsChanged: true}
		}
		return nil
	}
	return settings
}

func certificateProblem(err error) error {
	if refused, isRefused := errors.AsType[*tls.CertificateVerificationError](err); isRefused && len(refused.UnverifiedCertificates) > 0 {
		return &KeyError{Fingerprint: certificateMark(refused.UnverifiedCertificates[0])}
	}
	return err
}
