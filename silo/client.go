package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const maxFileSize = 10 << 20

var (
	errNotFound    = errors.New("introuvable")
	errRateLimited = errors.New("limite TSDB atteinte, reprise à la prochaine exécution")
	errBadKey      = errors.New("clé API refusée par TSDB")
)

type Subtitle struct {
	Language        string  `json:"language"`
	Format          string  `json:"format"`
	Cues            int     `json:"cues"`
	ReleaseName     string  `json:"release_name"`
	HearingImpaired bool    `json:"hearing_impaired"`
	AI              *string `json:"ai"`
	DownloadURL     string  `json:"download_url"`
}

type Lookup struct {
	Match struct {
		Score float64 `json:"score"`
	} `json:"match"`
	Title struct {
		Name      string `json:"name"`
		MediaType string `json:"media_type"`
		Year      int    `json:"year"`
	} `json:"title"`
	Subtitles struct {
		Items []Subtitle `json:"items"`
	} `json:"subtitles"`
}

type Client struct {
	Base   string
	APIKey string
	HTTP   *http.Client
}

func NewClient(key string) *Client {
	return &Client{Base: "https://api.thesubtitledb.org", APIKey: key, HTTP: &http.Client{Timeout: 30 * time.Second}}
}

// retryAfter lit l'attente demandée par l'API quand elle est saturée.
func retryAfter(res *http.Response) time.Duration {
	n, err := strconv.Atoi(res.Header.Get("Retry-After"))
	if err != nil || n < 0 || n > 60 {
		return -1
	}
	return time.Duration(n) * time.Second
}

func (c *Client) get(ctx context.Context, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "silo-plugin-tsdb/"+version)
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	// Une seule nouvelle tentative après un 503, au délai indiqué.
	if wait := retryAfter(res); res.StatusCode == http.StatusServiceUnavailable && wait >= 0 {
		res.Body.Close()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
		if res, err = c.HTTP.Do(req); err != nil {
			return nil, err
		}
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, errNotFound
	case http.StatusTooManyRequests:
		return nil, errRateLimited
	case http.StatusUnauthorized:
		return nil, errBadKey
	default:
		return nil, fmt.Errorf("TSDB a répondu %s", res.Status)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxFileSize+1))
	if err == nil && len(body) > maxFileSize {
		err = errors.New("réponse trop volumineuse")
	}
	return body, err
}

func (c *Client) Lookup(ctx context.Context, path string, q url.Values) (*Lookup, error) {
	body, err := c.get(ctx, c.Base+path+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	var l Lookup
	return &l, json.Unmarshal(body, &l)
}

// Download n'accepte que les URL de l'API, pour ne jamais envoyer la clé ailleurs.
func (c *Client) Download(ctx context.Context, u string) ([]byte, error) {
	if !strings.HasPrefix(u, c.Base+"/get/") {
		return nil, fmt.Errorf("URL de téléchargement inattendue : %q", u)
	}
	return c.get(ctx, u+"?remove_watermark=true")
}
