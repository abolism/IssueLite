package storage

import (
	"IssueLite/domain"
)

type Store interface {
	Load() ([]domain.Task, error)
	Save([]domain.Task) error
}
