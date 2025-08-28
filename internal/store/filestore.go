package store

import (
	"os"
	"sync"
)

type FileStore struct {
	mu   *sync.RWMutex
	File *os.File
}

func (f *FileStore) Add(record URLRecord) error {
	return nil
}

func (f *FileStore) Get(key string) string {
	return ""
}
