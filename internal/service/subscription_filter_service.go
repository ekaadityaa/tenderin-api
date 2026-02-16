package service

import (
	"strings"

	apperr "tenderin-api/internal/core/errors"
	"tenderin-api/internal/domain/entities"
	"tenderin-api/internal/domain/ports"
)

type SubscriptionFilterUpsertReq struct {
	JenisPengadaan  *string  `json:"jenis_pengadaan"`
	MetodePengadaan *string  `json:"metode_pengadaan"`
	Tahapan         *string  `json:"tahapan"`
	MinHPS          *float64 `json:"min_hps"`
	MaxHPS          *float64 `json:"max_hps"`
	MinPagu         *float64 `json:"min_pagu"`
	MaxPagu         *float64 `json:"max_pagu"`
	TahunAnggaran   *int     `json:"tahun_anggaran"`
}

type SubscriptionFilterService struct {
	subs ports.SubscriptionRepository
	repo ports.SubscriptionFilterRepository
}

func NewSubscriptionFilterService(subs ports.SubscriptionRepository, repo ports.SubscriptionFilterRepository) *SubscriptionFilterService {
	return &SubscriptionFilterService{subs: subs, repo: repo}
}

func (s *SubscriptionFilterService) Get(user *entities.User, subscriptionID uint64) (*entities.SubscriptionFilter, error) {
	sub, err := s.subs.GetByID(subscriptionID)
	if err != nil {
		return nil, apperr.Internal("gagal ambil subscription")
	}
	if sub == nil || sub.UserID != user.ID {
		return nil, apperr.NotFound("subscription tidak ditemukan")
	}

	f, err := s.repo.GetBySubscriptionID(subscriptionID)
	if err != nil {
		return nil, apperr.Internal("gagal ambil filter")
	}
	return f, nil
}

func (s *SubscriptionFilterService) Upsert(user *entities.User, subscriptionID uint64, req SubscriptionFilterUpsertReq) (*entities.SubscriptionFilter, error) {
	sub, err := s.subs.GetByID(subscriptionID)
	if err != nil {
		return nil, apperr.Internal("gagal ambil subscription")
	}
	if sub == nil || sub.UserID != user.ID {
		return nil, apperr.NotFound("subscription tidak ditemukan")
	}

	// RULE PLAN: FREE tidak boleh set jenis_pengadaan
	if req.JenisPengadaan != nil && strings.TrimSpace(*req.JenisPengadaan) != "" && !user.Plan.AllowFilterJenisPengadaan {
		return nil, apperr.Forbidden("filter jenis_pengadaan hanya tersedia di plan STARTER")
	}

	f := &entities.SubscriptionFilter{
		SubscriptionID:  subscriptionID,
		JenisPengadaan:  req.JenisPengadaan,
		MetodePengadaan: req.MetodePengadaan,
		Tahapan:         req.Tahapan,
		MinHPS:          req.MinHPS,
		MaxHPS:          req.MaxHPS,
		MinPagu:         req.MinPagu,
		MaxPagu:         req.MaxPagu,
		TahunAnggaran:   req.TahunAnggaran,
	}

	if err := s.repo.UpsertBySubscriptionID(f); err != nil {
		return nil, apperr.Internal("gagal simpan filter")
	}
	return f, nil
}

func (s *SubscriptionFilterService) Delete(user *entities.User, subscriptionID uint64) error {
	sub, err := s.subs.GetByID(subscriptionID)
	if err != nil {
		return apperr.Internal("gagal ambil subscription")
	}
	if sub == nil || sub.UserID != user.ID {
		return apperr.NotFound("subscription tidak ditemukan")
	}
	if err := s.repo.DeleteBySubscriptionID(subscriptionID); err != nil {
		return apperr.Internal("gagal hapus filter")
	}
	return nil
}
