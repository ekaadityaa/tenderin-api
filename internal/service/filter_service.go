package service

import (
	apperr "tenderin-api/internal/core/errors"
	"tenderin-api/internal/domain/entities"
	"tenderin-api/internal/domain/ports"
)

type FilterService struct{ repo ports.FilterRepository }

func NewFilterService(r ports.FilterRepository) *FilterService { return &FilterService{repo: r} }

func (s *FilterService) Upsert(user *entities.User, f *entities.UserFilter) (*entities.UserFilter, error) {
	if !user.Plan.AllowFilterJenisPengadaan && f.JenisPengadaan != nil && *f.JenisPengadaan != "" {
		return nil, apperr.Forbidden("filter jenis_pengadaan hanya tersedia di plan STARTER")
	}
	f.UserID = user.ID
	if err := s.repo.Upsert(f); err != nil {
		return nil, apperr.Internal("gagal simpan filter")
	}
	out, err := s.repo.GetByUser(user.ID)
	if err != nil {
		return f, nil
	}
	return out, nil
}
