package domain

import "errors"

var (
	Invalid     = errors.New("invalid request")
	NotFound    = errors.New("not found")
	Forbidden   = errors.New("wrong location")
	Conflict    = errors.New("conflicting operation")
	InvalidCode = errors.New("invalid or expired pickup code")
	Limited     = errors.New("rate limit exceeded")
)
