package service

import "holod/internal/domain"

// StorageService — работа с местами хранения
type StorageService struct {
	items []domain.Storage
}

// NewStorageService — инициализация сервиса
func NewStorageService() *StorageService {
	return &StorageService{
		items: []domain.Storage{
			{
				ID:       "kitchen_fridge",
				Name:     "Кухня — холодильник",
				Tip:      domain.TipFridge,
				Location: "Кухня",
			},
			{
				ID:       "saray_freezer_vert",
				Name:     "Сарай — морозилка вертикальная",
				Tip:      domain.TipFreezerVert,
				Location: "Сарай",
			},
			{
				ID:       "saray_freezer_chest",
				Name:     "Сарай — ларь морозильный",
				Tip:      domain.TipFreezerChest,
				Location: "Сарай",
			},
			{
				ID:       "saray_cold",
				Name:     "Сарай — холодное хранение",
				Tip:      domain.TipColdStorage,
				Location: "Сарай",
			},
		},
	}
}

// List — список всех мест хранения
func (s *StorageService) List() []domain.Storage {
	return s.items
}
