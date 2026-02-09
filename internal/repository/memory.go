package repository

import "sync"

type MemoryRepo struct {
	mu sync.RWMutex
	m  map[string]string
}

func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{m: make(map[string]string)}
}

func (r *MemoryRepo) Save(id, original string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.m[id]; exists {
		return false
	}
	r.m[id] = original
	return true
}

func (r *MemoryRepo) Get(id string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	v, ok := r.m[id]
	return v, ok
}
