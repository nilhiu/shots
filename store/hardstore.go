package store

import (
	"context"
	"errors"
	"maps"
	"sync"

	"github.com/nilhiu/shots/id"
)

var (
	ErrLongURLNotFound = errors.New("long url for the given id wasn't found")
)

type hardStore struct {
	mux sync.RWMutex
	m   map[string]string
}

func (h *hardStore) GetLongURL(ctx context.Context, id string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	h.mux.RLock()
	defer h.mux.RUnlock()

	url, ok := h.m[id]
	if !ok {
		return "", ErrLongURLNotFound
	}
	return url, nil
}

func (h *hardStore) PutLongURL(ctx context.Context, url string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	code, err := id.Base62()
	if err != nil {
		return "", err
	}

	h.mux.Lock()
	defer h.mux.Unlock()

	h.m[code] = url
	return code, nil
}

func (h *hardStore) Close() error {
	return nil
}

func NewHardStore(init map[string]string) Store {
	m := make(map[string]string, len(init))
	maps.Copy(m, init)

	return &hardStore{
		m: m,
	}
}
