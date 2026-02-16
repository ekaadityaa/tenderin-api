package service

import (
	"tenderin-api/internal/domain/entities"
	"tenderin-api/internal/domain/ports"
)

type PlanService struct{ repo ports.PlanRepository }

func NewPlanService(r ports.PlanRepository) *PlanService { return &PlanService{repo: r} }

func (s *PlanService) List() ([]entities.Plan, error) { return s.repo.List() }
