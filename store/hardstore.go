package store

import (
	"errors"

	"github.com/nilhiu/shots/id"
)

var (
	ErrLongURLNotFound = errors.New("long url for the given id wasn't found")
)

type hardStore struct {
	m map[string]string
}

func (h *hardStore) GetLongURL(id string) (string, error) {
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

	h.m[code] = url
	return code, nil
}

func NewHardStore(init map[string]string) Store {
	return &hardStore{init}
}
