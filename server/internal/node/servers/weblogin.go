package servers

import (
	"net/http"
	"slices"

	"github.com/studio-b12/gowebdav"
)

type basicLogin struct {
	login    string
	password string
}

func (b basicLogin) Authorize(_ *http.Client, request *http.Request, _ string) error {
	request.SetBasicAuth(b.login, b.password)
	return nil
}

func (basicLogin) Verify(_ *http.Client, answer *http.Response, _ string) (bool, error) {
	if answer.StatusCode == http.StatusUnauthorized {
		return false, ErrLogin
	}
	return false, nil
}

func (b basicLogin) Clone() gowebdav.Authenticator { return b }

func (basicLogin) Close() error { return nil }

type digestLogin struct{ gowebdav.Authenticator }

func (d digestLogin) Authorize(client *http.Client, request *http.Request, _ string) error {
	return d.Authenticator.Authorize(client, request, request.URL.RequestURI())
}

func (d digestLogin) Clone() gowebdav.Authenticator { return digestLogin{d.Authenticator.Clone()} }

func webLogin(server Server) gowebdav.Authorizer {
	made := gowebdav.NewEmptyAuth()
	if server.Login == "" {
		return made
	}
	ways := []string{"digest", "basic"}
	if server.IsEncrypted {
		slices.Reverse(ways)
	}
	for _, way := range ways {
		made.AddAuthenticator(way, func(_ *http.Client, answer *http.Response, _ string) (gowebdav.Authenticator, error) {
			if way == "basic" {
				return basicLogin{login: server.Login, password: server.Password}, nil
			}
			inner, err := gowebdav.NewDigestAuth(server.Login, server.Password, answer)
			return digestLogin{inner}, err
		})
	}
	return made
}
