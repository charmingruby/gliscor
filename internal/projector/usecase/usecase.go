package usecase

import (
	"sync"

	"github.com/charmingruby/gliscor/internal/projector/repository"
)

type Usecase struct {
	projectionRepo *repository.ProjectionRepository
	mu             sync.Mutex
}

func New(projectionRepo *repository.ProjectionRepository) *Usecase {
	return &Usecase{projectionRepo: projectionRepo}
}
