package pickup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
)

var ErrUnavailable = errors.New("logistics unavailable")
var ErrInactive = errors.New("unknown or inactive pickup point")

type Client struct {
	URL     string
	Timeout time.Duration
}

func (c Client) Check(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+"/logistics/pickup-points/"+id.String(), nil)
	if err != nil {
		return ErrUnavailable
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return ErrInactive
	}
	var p struct {
		ID     uuid.UUID `json:"id"`
		Active bool      `json:"is_active"`
	}
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&p) != nil || p.ID != id {
		return ErrUnavailable
	}
	if !p.Active {
		return ErrInactive
	}
	return nil
}
