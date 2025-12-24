package store

import (
	"log"

	bolt "go.etcd.io/bbolt"
)

func OpenDB(path string) *bolt.DB {
	db, err := bolt.Open(path, 0600, nil)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte("produkty"))
		return err
	})
	if err != nil {
		log.Fatal(err)
	}

	return db
}
