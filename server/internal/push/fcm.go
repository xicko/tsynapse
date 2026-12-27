package push

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"golang.org/x/sync/singleflight"
)

const (
	providerFCM     = "fcm"
	providerGoogle  = "google sign-in"
	fcmAddress      = "https://fcm.googleapis.com"
	fcmScope        = "https://www.googleapis.com/auth/firebase.messaging"
	fcmUnregistered = "UNREGISTERED"
	fcmOtherProject = "SENDER_ID_MISMATCH"
	fcmQuotaDelay   = time.Minute
)

type fcmSender struct {
	client  *http.Client
	address string
	project string
	access  oauth2.TokenSource
	signIn  singleflight.Group

	newAccess func() oauth2.TokenSource
}

type fcmProblem struct {
	Error struct {
		Status  string `json:"status"`
		Details []struct {
			ErrorCode string `json:"errorCode"`
		} `json:"details"`
	} `json:"error"`
}

func openFCM(ctx context.Context, client *http.Client, address, credentialsFile string) (*fcmSender, error) {
	credentials, err := os.ReadFile(filepath.Clean(credentialsFile))
	if err != nil {
		return nil, err
	}
	account, err := google.JWTConfigFromJSON(credentials, fcmScope)
	if err != nil {
		return nil, err
	}
	if !isPrivateKey(account.PrivateKey) {
		return nil, errors.New("the private key is not valid")
	}
	var project struct {
		ID string `json:"project_id"`
	}
	if err := json.Unmarshal(credentials, &project); err != nil {
		return nil, err
	}
	if project.ID == "" {
		return nil, errors.New("the project id is missing")
	}
	newAccess := func() oauth2.TokenSource {
		return account.TokenSource(context.WithValue(ctx, oauth2.HTTPClient, client))
	}
	return &fcmSender{
		client:    client,
		address:   address + "/v1/projects/" + url.PathEscape(project.ID) + "/messages:send",
		project:   project.ID,
		access:    newAccess(),
		newAccess: newAccess,
	}, nil
}

func isPrivateKey(key []byte) bool {
	if block, _ := pem.Decode(key); block != nil {
		key = block.Bytes
	}
	if _, err := x509.ParsePKCS8PrivateKey(key); err == nil {
		return true
	}
	_, err := x509.ParsePKCS1PrivateKey(key)
	return err == nil
}

func (f *fcmSender) send(ctx context.Context, made fcmMessage) error {
	bearer, err := f.bearer(ctx)
	if err != nil {
		return err
	}
	received, err := post(ctx, f.client, f.address, bearer, fcmRequest{Message: made})
	if err != nil {
		return &failure{provider: providerFCM, cause: err}
	}
	if received.accepted() {
		return nil
	}
	failed := &failure{
		provider:   providerFCM,
		status:     received.status,
		code:       fcmCode(received.body),
		retryAfter: received.retryAfter,
	}
	if received.status == http.StatusTooManyRequests && received.retryAfter == "" {
		failed.leastDelay = fcmQuotaDelay
	}
	return failed
}

func (f *fcmSender) bearer(ctx context.Context) (string, error) {
	signedIn := f.signIn.DoChan("", func() (any, error) { return f.access.Token() })
	select {
	case result := <-signedIn:
		if result.Err != nil {
			return "", signInFailure(result.Err)
		}
		access, valid := result.Val.(*oauth2.Token)
		if !valid {
			return "", fmt.Errorf("sign in to google: unexpected answer %T", result.Val)
		}
		return access.AccessToken, nil
	case <-ctx.Done():
		return "", fmt.Errorf("sign in to google: %w", ctx.Err())
	}
}

func signInFailure(err error) error {
	var refused *oauth2.RetrieveError
	if !errors.As(err, &refused) {
		return &failure{provider: providerGoogle, cause: err}
	}
	var problem struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(refused.Body, &problem)
	return &failure{
		provider:   providerGoogle,
		status:     refused.Response.StatusCode,
		code:       problem.Error,
		retryAfter: refused.Response.Header.Get("Retry-After"),
	}
}

func fcmCode(body []byte) string {
	var problem fcmProblem
	if err := json.Unmarshal(body, &problem); err != nil {
		return ""
	}
	for _, detail := range problem.Error.Details {
		if detail.ErrorCode != "" {
			return detail.ErrorCode
		}
	}
	return problem.Error.Status
}
