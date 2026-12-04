package api

import (
	"context"
	"net/url"
	"time"
)

type BrokerAuth interface {
	Name() string
	LoginURL() string
	Complete(ctx context.Context, query url.Values) error
	LoggedIn() (bool, time.Time)
	Logout()
}
