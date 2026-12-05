package service

import (
	"context"
	"time"
	"tomagotchi/internal/model"
	"tomagotchi/internal/repository"
)

type PetService struct {
	repo *repository.PetRepository
}

func NewPetService(repo *repository.PetRepository) *PetService {
	return &PetService{repo: repo}
}
func (s *PetService) GetPet(ctx context.Context, id int) (model.Pet, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return p, err
	}
	now := time.Now()
	decay := int(now.Sub(p.LastUpdated).Minutes()) / 10
	if decay > 0 {
		p.Hunger = max(0, p.Hunger-decay)
		p.Happiness = max(0, p.Happiness-decay)
		p.Energy = max(0, p.Energy-decay)
		p.LastUpdated = now
		err = s.repo.UpdateStats(ctx, p)
	}
	return p, err
}
func (s *PetService) PerformAction(ctx context.Context, id int, action string) (model.Pet, error) {
	p, err := s.GetPet(ctx, id)
	if err != nil {
		return p, err
	}

	switch action {
	case "feed":
		p.Hunger = min(100, p.Hunger+20)
	case "play":
		p.Happiness = min(100, p.Happiness+20)
		p.Energy = min(100, p.Energy-20)
	case "sleep":
		p.Energy = min(100, p.Energy+30)
	}
	p.LastUpdated = time.Now()
	err = s.repo.UpdateStats(ctx, p)
	return p, err
}
func (s *PetService) SetPhoto(ctx context.Context, id int, photoURL string) (model.Pet, error) {
	if err := s.repo.UpdatePhoto(ctx, id, photoURL); err != nil {
		return model.Pet{}, err
	}
	return s.GetPet(ctx, id)
}
