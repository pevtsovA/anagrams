package storage

import (
	"anagrams/internal/model"
	"errors"
	"sync"
)

type Storage struct {
	mu    sync.RWMutex
	store map[string]*model.AnagramTask
}

func NewStorage() *Storage {
	return &Storage{
		store: make(map[string]*model.AnagramTask),
	}
}

func (r *Storage) SaveTask(task *model.AnagramTask) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.store[task.TaskID] = task
}

func (r *Storage) GetTask(id string) (*model.AnagramTask, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, exists := r.store[id]
	if !exists {
		return nil, errors.New("task not found")
	}
	return t, nil
}
