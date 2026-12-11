package service

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"event-management-system/ent"
	"event-management-system/internal/repository"
)

type AttendeeService interface {
	Register(ctx context.Context, name, email, phone string) (*ent.Attendee, error)
	GetAll(ctx context.Context) ([]*ent.Attendee, error)
	GetByID(ctx context.Context, id int) (*ent.Attendee, error)
	Update(ctx context.Context, id int, name, email, phone string) (*ent.Attendee, error)
}

type attendeeService struct {
	repo repository.AttendeeRepository
}

func NewAttendeeService(repo repository.AttendeeRepository) AttendeeService {
	return &attendeeService{repo: repo}
}

func (s *attendeeService) Register(ctx context.Context, name, email, phone string) (*ent.Attendee, error) {
	if strings.TrimSpace(name) == "" || strings.TrimSpace(email) == "" || strings.TrimSpace(phone) == "" {
		return nil, errors.New("name, email and phone are required")
	}

	validEmail := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !validEmail.MatchString(email) {
		return nil, errors.New("invalid email address")
	}

	return s.repo.Create(ctx, name, email, phone)
}

func (s *attendeeService) GetAll(ctx context.Context) ([]*ent.Attendee, error) {
	return s.repo.GetAll(ctx)
}

func (s *attendeeService) GetByID(ctx context.Context, id int) (*ent.Attendee, error) {
	if id <= 0 {
		return nil, errors.New("invalid attendee ID")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *attendeeService) Update(ctx context.Context, id int, name, email, phone string) (*ent.Attendee, error) {
	if id <= 0 || strings.TrimSpace(name) == "" || strings.TrimSpace(phone) == "" {
		return nil, errors.New("valid attendee ID, name and phone are required")
	}

	validEmail := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !validEmail.MatchString(email) {
		return nil, errors.New("invalid email address")
	}

	return s.repo.Update(ctx, id, name, email, phone)
}
