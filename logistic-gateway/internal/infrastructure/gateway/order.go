package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	l "github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
)

type Order struct {
	URL, Key string
	Timeout  time.Duration
}

func (o Order) Complete(ctx context.Context, e l.Transition) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, o.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.URL+"/internal/orders/handover", bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("X-Service-Key", o.Key)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 204 {
		return fmt.Errorf("order completion returned %s", res.Status)
	}
	return nil
}
