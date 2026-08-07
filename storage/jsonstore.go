package storage

import (
	"IssueLite/domain"
)

type Store interface {
	Load() ([]domain.Task, error)
	Store([]domain.Task) error
}

