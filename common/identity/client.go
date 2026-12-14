package identity

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrUnauthorized = errors.New("unauthorized")
var ErrUnavailable = errors.New("identity unavailable")

type Client struct {
	base string
	http *http.Client
}

func New(base string, timeout time.Duration) *Client {
	return &Client{strings.TrimRight(base, "/"), &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *Client) get(ctx context.Context, path, auth string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return nil, ErrUnavailable
	}
	request.Header.Set("Authorization", auth)
	response, err := c.http.Do(request)
	if err != nil {
		return nil, ErrUnavailable
	}
	if response.StatusCode == http.StatusOK {
		return response, nil
	}
	response.Body.Close()
	if response.StatusCode == http.StatusUnauthorized {
		return nil, ErrUnauthorized
	}
	return nil, ErrUnavailable
}

func (c *Client) User(ctx context.Context, auth string) (uuid.UUID, error) {
	if auth == "" {
		return uuid.Nil, ErrUnauthorized
	}
	res, err := c.get(ctx, "/auth/validate", auth)
	if err != nil {
		return uuid.Nil, err
	}
	defer res.Body.Close()
	id, err := uuid.Parse(res.Header.Get("X-Account-ID"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, ErrUnavailable
	}
	return id, nil
}

func (c *Client) HasPoint(ctx context.Context, auth string, id uuid.UUID) (bool, error) {
	res, err := c.get(ctx, "/users/me/addresses", auth)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	var addresses []struct {
		ID uuid.UUID `json:"pickup_point_id"`
	}
	if err = json.NewDecoder(res.Body).Decode(&addresses); err != nil {
		return false, ErrUnavailable
	}
	for _, a := range addresses {
		if a.ID == id {
			return true, nil
		}
	}
	return false, nil
}
