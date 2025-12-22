package repo

import "holod/internal/model"

type ProdRepo interface {
	ListAll() ([]model.Prod, error)
}
