package store

import (
	"encoding/json"
	"holod/internal/model"
	"time"

	bolt "go.etcd.io/bbolt"
)

type HistoryStore struct {
	db *bolt.DB
}

func NewHistoryStore(db *bolt.DB) *HistoryStore {
	db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte("history"))
		return err
	})
	return &HistoryStore{db: db}
}

func (s *HistoryStore) Add(e model.HistoryEvent) {
	if e.Vremya.IsZero() {
		e.Vremya = time.Now()
	}

	data, _ := json.Marshal(e)

	s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte("history"))
		return b.Put([]byte(e.ID), data)
	})
}

func (s *HistoryStore) List() []model.HistoryEvent {
	out := []model.HistoryEvent{}

	s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte("history"))
		b.ForEach(func(_, v []byte) error {
			var e model.HistoryEvent
			if err := json.Unmarshal(v, &e); err == nil {
				out = append(out, e)
			}
			return nil
		})
		return nil
	})

	return out
}
