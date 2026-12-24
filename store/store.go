package store

import "context"

type Store interface {
	GetLongURL(ctx context.Context, id string) (string, error)
	PutLongURL(ctx context.Context, url string) (string, error)
	Close() error
}
