package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/net/html"
)

const (
	playStoreAddress = "https://play.google.com"
	playStoreTimeout = 10 * time.Second
	listingSizeLimit = 8 << 20
	listingDataType  = "application/ld+json"
)

var errAppNotFound = errors.New("the store does not list this app")

type appDetails struct {
	Name      string
	IconURL   string
	Category  string
	Publisher string
}

type playStore struct {
	address string
	client  *http.Client
}

func newPlayStore() playStore {
	return playStore{
		address: playStoreAddress,
		client: &http.Client{
			Timeout: playStoreTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (p playStore) Find(ctx context.Context, appID string) (details appDetails, err error) {
	query := url.Values{"id": {appID}, "hl": {"en"}}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, p.address+"/store/apps/details?"+query.Encode(), nil)
	if err != nil {
		return appDetails{}, fmt.Errorf("ask google play: %w", err)
	}
	response, err := p.client.Do(request)
	if err != nil {
		return appDetails{}, fmt.Errorf("ask google play: %w", err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	switch response.StatusCode {
	case http.StatusOK:
		return readListing(io.LimitReader(response.Body, listingSizeLimit))
	case http.StatusNotFound:
		return appDetails{}, errAppNotFound
	default:
		return appDetails{}, fmt.Errorf("google play answered %d", response.StatusCode)
	}
}

func readListing(page io.Reader) (appDetails, error) {
	tokenizer := html.NewTokenizer(page)
	inListing := false
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			if err := tokenizer.Err(); !errors.Is(err, io.EOF) {
				return appDetails{}, fmt.Errorf("read the google play page: %w", err)
			}
			return appDetails{}, errors.New("the google play page describes no app")
		case html.StartTagToken:
			inListing = isListing(tokenizer.Token())
		case html.TextToken:
			if inListing {
				return parseListing(tokenizer.Text())
			}
		default:
			inListing = false
		}
	}
}

func isListing(token html.Token) bool {
	if token.Data != "script" {
		return false
	}
	for _, attribute := range token.Attr {
		if attribute.Key == "type" && attribute.Val == listingDataType {
			return true
		}
	}
	return false
}

func parseListing(document []byte) (appDetails, error) {
	var listing struct {
		Name     string `json:"name"`
		Image    string `json:"image"`
		Category string `json:"applicationCategory"`
		Author   struct {
			Name string `json:"name"`
		} `json:"author"`
	}
	if err := json.Unmarshal(document, &listing); err != nil {
		return appDetails{}, fmt.Errorf("parse the google play listing: %w", err)
	}
	icon, err := url.Parse(listing.Image)
	if err != nil || icon.Scheme != "https" || icon.Host == "" || listing.Name == "" {
		return appDetails{}, errors.New("the google play listing is incomplete")
	}
	return appDetails{
		Name: storable(listing.Name), IconURL: listing.Image,
		Category: storable(listing.Category), Publisher: storable(listing.Author.Name),
	}, nil
}
