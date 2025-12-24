
package store

import (
	"encoding/json"
	"time"

	"holod/internal/model"

	bolt "go.etcd.io/bbolt"
)

type ProduktStore struct {
	db *bolt.DB
}

var bucketProdukty = []byte("produkty")

func NewProduktStore(path string) (*ProduktStore, error) {
	db, err := bolt.Open(path, 0600, &bolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		return nil, err
	}

	err = db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists(bucketProdukty)
		return err
	})
	if err != nil {
		return nil, err
	}

	return &ProduktStore{db: db}, nil
}

func (s *ProduktStore) Add(p model.Produkt) {
	s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketProdukty)
		data, _ := json.Marshal(p)
		return b.Put([]byte(p.ID), data)
	})
}

func (s *ProduktStore) List() []model.Produkt {
	res := []model.Produkt{}

	s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketProdukty)
		return b.ForEach(func(_, v []byte) error {
			var p model.Produkt
			json.Unmarshal(v, &p)
			res = append(res, p)
			return nil
		})
	})

	return res
}
