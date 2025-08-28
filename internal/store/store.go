package store

import (
	"fmt"
)

type Storer interface {
	Get(key string) string
	Add(record URLRecord) error
	ShowAll() map[string]string
}
type URLRecord struct {
	Key, Url string
}

func (s URLRecord) String() string {
	return fmt.Sprintf("http://localhost:9000/%s", s.Key)
}
