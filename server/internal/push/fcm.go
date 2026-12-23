package push

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"golang.org/x/sync/singleflight"
)

const (
	providerFCM      = "fcm"
	providerGoogle   = "google sign-in"
	fcmAddress       = "https://fcm.googleapis.com"
	fcmScope         = "https://www.googleapis.com/auth/firebase.messaging"
	fcmUnregistered  = "UNREGISTERED"
	fcmQuotaDelay    = time.Minute
	fcmLongestLife   = 28 * 24 * time.Hour
	channelDefault   = "default"
	channelUrgent    = "urgent"
	channelQuiet     = "quiet"
	categoryKey      = "category"
	appleUrgent      = "10"
	appleConsiderate = "5"
)

type fcmSender struct {
	client  *http.Client
	address string
	access  oauth2.TokenSource
	signIn  singleflight.Group
}

type fcmRequest struct {
	Message fcmMessage `json:"message"`
}

type fcmMessage struct {
	Token        string            `json:"token"`
	Notification fcmNotification   `json:"notification"`
	Data         map[string]string `json:"data,omitempty"`
	Android      fcmAndroid        `json:"android"`
	Apple        fcmApple          `json:"apns"`
}

type fcmNotification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type fcmAndroid struct {
	Priority     string                 `json:"priority"`
	TimeToLive   string                 `json:"ttl"`
	Notification fcmAndroidNotification `json:"notification"`
}

type fcmAndroidNotification struct {
	ChannelID string `json:"channel_id"`
	Tag       string `json:"tag"`
	EventTime string `json:"event_time,omitempty"`
}

type fcmApple struct {
	Headers map[string]string `json:"headers"`
	Payload map[string]any    `json:"payload,omitempty"`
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
	return &fcmSender{
		client:  client,
		address: address + "/v1/projects/" + url.PathEscape(project.ID) + "/messages:send",
		access:  account.TokenSource(context.WithValue(ctx, oauth2.HTTPClient, client)),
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

func (f *fcmSender) send(ctx context.Context, token string, outgoing message, now time.Time) error {
	bearer, err := f.bearer(ctx)
	if err != nil {
		return err
	}
	received, err := post(ctx, f.client, f.address, bearer, fcmRequest{Message: newFCMMessage(token, outgoing, now)})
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

func newFCMMessage(token string, outgoing message, now time.Time) fcmMessage {
	data := make(map[string]string, len(outgoing.Data)+1)
	maps.Copy(data, outgoing.Data)
	data[categoryKey] = outgoing.Category

	made := fcmMessage{
		Token:        token,
		Notification: fcmNotification{Title: outgoing.Title, Body: outgoing.Body},
		Data:         data,
		Android: fcmAndroid{
			Priority:     "NORMAL",
			TimeToLive:   timeToLive(outgoing, now),
			Notification: fcmAndroidNotification{ChannelID: channelOf(outgoing), Tag: outgoing.Key},
		},
		Apple: fcmApple{
			Headers: map[string]string{
				"apns-priority":    appleConsiderate,
				"apns-collapse-id": shortKey(outgoing.Key),
				"apns-expiration":  strconv.FormatInt(outgoing.ExpiresAt.Unix(), 10),
			},
		},
	}
	if !outgoing.HappenedAt.IsZero() {
		made.Android.Notification.EventTime = outgoing.HappenedAt.UTC().Format(time.RFC3339Nano)
	}
	if outgoing.Urgent {
		made.Android.Priority = "HIGH"
		made.Apple.Headers["apns-priority"] = appleUrgent
		made.Apple.Payload = map[string]any{"aps": map[string]string{"sound": "default"}}
	}
	return made
}

func channelOf(outgoing message) string {
	switch {
	case outgoing.Urgent:
		return channelUrgent
	case outgoing.Quiet:
		return channelQuiet
	default:
		return channelDefault
	}
}

func timeToLive(outgoing message, now time.Time) string {
	left := min(outgoing.ExpiresAt.Sub(now), fcmLongestLife)
	return strconv.FormatInt(int64(max(left, time.Second)/time.Second), 10) + "s"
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
