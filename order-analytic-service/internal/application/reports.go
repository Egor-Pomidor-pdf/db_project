package application

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"time"
)

var ErrInvalid = errors.New("invalid report parameters")

type Query struct {
	Report                  string
	From, To                time.Time
	Limit, Offset, MinUnits int
	Ascending               bool
}

type Reader interface {
	Read(context.Context, Query) ([]json.RawMessage, error)
}

type Service struct {
	Reader Reader
}

type Page struct {
	From   string            `json:"from"`
	To     string            `json:"to"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
	Items  []json.RawMessage `json:"items"`
}

func (s Service) Run(ctx context.Context, report string, params url.Values) (Page, error) {
	q, err := parse(report, params, time.Now())
	if err != nil {
		return Page{}, err
	}
	rows, err := s.Reader.Read(ctx, q)
	if err != nil {
		return Page{}, err
	}
	return Page{From: q.From.Format(time.DateOnly), To: q.To.Format(time.DateOnly), Limit: q.Limit, Offset: q.Offset, Items: rows}, nil
}

func parse(report string, params url.Values, now time.Time) (Query, error) {
	end := now.UTC().Truncate(24*time.Hour).AddDate(0, 0, 1)
	q := Query{Report: report, To: end, Limit: 50, MinUnits: 1}
	for name, values := range params {
		if len(values) != 1 {
			return Query{}, ErrInvalid
		}
		v := values[0]
		var err error
		switch name {
		case "from":
			q.From, err = time.Parse(time.DateOnly, v)
		case "to":
			q.To, err = time.Parse(time.DateOnly, v)
		case "limit":
			q.Limit, err = strconv.Atoi(v)
		case "offset":
			q.Offset, err = strconv.Atoi(v)
		case "min_units":
			if report != "top-products" {
				return Query{}, ErrInvalid
			}
			q.MinUnits, err = strconv.Atoi(v)
		case "direction":
			if v != "asc" && v != "desc" {
				return Query{}, ErrInvalid
			}
			q.Ascending = v == "asc"
		default:
			return Query{}, ErrInvalid
		}
		if err != nil {
			return Query{}, ErrInvalid
		}
	}
	if !params.Has("from") {
		q.From = q.To.AddDate(0, 0, -30)
	}
	if q.From.Year() < 1 || !q.To.After(q.From) || q.To.Sub(q.From) > 366*24*time.Hour ||
		q.Limit < 1 || q.Limit > 200 || q.Offset < 0 || q.Offset > 100000 || q.MinUnits < 1 {
		return Query{}, ErrInvalid
	}
	return q, nil
}
