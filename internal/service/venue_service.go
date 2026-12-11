package service

import (
	"context"
	"errors"
	"strings"

	"event-management-system/ent"
	"event-management-system/internal/repository"
)

type VenueService interface {
	Create(ctx context.Context, name, address string, capacity int) (*ent.Venue, error)
	GetAll(ctx context.Context) ([]*ent.Venue, error)
	GetByID(ctx context.Context, id int) (*ent.Venue, error)
	Update(ctx context.Context, id int, name, address string, capacity int) (*ent.Venue, error)
	Delete(ctx context.Context, id int) error
}

type venueService struct {
	repo repository.VenueRepository
}

func NewVenueService(repo repository.VenueRepository) VenueService {
	return &venueService{repo: repo}
}

func (s *venueService) Create(ctx context.Context, name, address string, capacity int) (*ent.Venue, error) {
	if strings.TrimSpace(name) == "" || strings.TrimSpace(address) == "" {
		return nil, errors.New("venue name and address are required")
	}
	if capacity <= 0 {
		return nil, errors.New("venue capacity must be greater than zero")
	}
	return s.repo.Create(ctx, name, address, capacity)
}

func (s *venueService) GetAll(ctx context.Context) ([]*ent.Venue, error) {
	return s.repo.GetAll(ctx)
}

func (s *venueService) GetByID(ctx context.Context, id int) (*ent.Venue, error) {
	if id <= 0 {
		return nil, errors.New("invalid venue ID")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *venueService) Update(ctx context.Context, id int, name, address string, capacity int) (*ent.Venue, error) {
	if id <= 0 || strings.TrimSpace(name) == "" || strings.TrimSpace(address) == "" {
		return nil, errors.New("valid venue ID, name and address are required")
	}

	if capacity <= 0 {
		return nil, errors.New("venue capacity must be greater than zero")
	}

	events, err := s.repo.GetEvents(ctx, id)
	if err != nil {
		return nil, err
	}

	for _, event := range events {
		if capacity < event.TotalCapacity {
			return nil, errors.New("venue capacity cannot be reduced below an existing event's ticket capacity")
		}
	}

	return s.repo.Update(ctx, id, name, address, capacity)
}

func (s *venueService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return errors.New("invalid venue ID")
	}
	return s.repo.Delete(ctx, id)
}
