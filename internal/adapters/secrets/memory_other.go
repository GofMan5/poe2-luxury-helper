//go:build !windows

package secrets

import "sync"

// MemoryStore is an in-memory fallback for non-Windows development and tests.
type MemoryStore struct {
	mu   sync.Mutex
	data map[string]string
}

// NewStore creates an in-memory credential store.
func NewStore(_ string) (*MemoryStore, error) {
	return &MemoryStore{data: map[string]string{}}, nil
}

func (m *MemoryStore) Get(key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.data[key], nil
}

func (m *MemoryStore) Set(key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = value
	return nil
}

func (m *MemoryStore) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}
