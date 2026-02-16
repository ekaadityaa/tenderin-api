package service

import (
	"tenderin-api/internal/domain/entities"
	"tenderin-api/internal/domain/ports"
)

type LPSEService struct{ repo ports.LPSERepository }

func NewLPSEService(r ports.LPSERepository) *LPSEService { return &LPSEService{repo: r} }

func (s *LPSEService) ListActive() ([]entities.LPSESource, error) { return s.repo.ListActive() }
