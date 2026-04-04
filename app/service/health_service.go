package service

import (
	"context"

	"github.com/ShiranaiZo/template-golang/app/repository"
)

type HealthService interface {
	GetHealthStatus(ctx context.Context) (string, error)
}

type healthService struct {
	repo repository.HealthRepository
}

func NewHealthService(repo repository.HealthRepository) HealthService {
	return &healthService{repo: repo}
}

func (s *healthService) GetHealthStatus(ctx context.Context) (string, error) {
	err := s.repo.CheckHealth(ctx)
	if err != nil {
		return "Database connection failed", err
	}
	return "Successfully running", nil
}
