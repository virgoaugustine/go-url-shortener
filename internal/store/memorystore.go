package store

import "sync"

type MemoryStore struct {
	mu   sync.RWMutex
	URLs map[string]string
}

func (m *MemoryStore) Add(r URLRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.URLs[r.Key] = r.Url
	return nil
}

func (m *MemoryStore) Get(key string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if val, ok := m.URLs[key]; ok {
		return val
	}
	return ""
}

func (m *MemoryStore) ShowAll() map[string]string {
	return m.URLs
}

func NewMemorystore() *MemoryStore {
	return &MemoryStore{
		URLs: make(map[string]string),
	}
}
