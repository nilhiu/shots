package store

type Store interface {
	GetLongURL(id string) (string, error)
	PutLongURL(url string) (string, error)
}
