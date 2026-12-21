package store

import (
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

func (h *hardStore) GetLongURL(id string) (string, error) {
	h.mux.RLock()
	defer h.mux.RUnlock()

	url, ok := h.m[id]
	if !ok {
		return "", ErrLongURLNotFound
	}
	return url, nil
}

func (h *hardStore) PutLongURL(url string) (string, error) {
	code, err := id.Base62()
	if err != nil {
		return "", err
	}

	h.mux.Lock()
	defer h.mux.Unlock()

	h.m[code] = url
	return code, nil
}

func NewHardStore(init map[string]string) Store {
	m := make(map[string]string, len(init))
	maps.Copy(m, init)

	return &hardStore{
		m: m,
	}
}
