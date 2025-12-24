package store

import "holod/internal/model"

type TovarStore struct {
	byShtrih map[string]*model.Tovar
}

func NewTovarStore() *TovarStore {
	return &TovarStore{
		byShtrih: make(map[string]*model.Tovar),
	}
}

func (s *TovarStore) GetByShtrih(shtrih string) (*model.Tovar, bool) {
	t, ok := s.byShtrih[shtrih]
	return t, ok
}

func (s *TovarStore) Save(t *model.Tovar) {
	s.byShtrih[t.Shtrih] = t
}
