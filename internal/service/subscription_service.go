package service

import (
	apperr "tenderin-api/internal/core/errors"
	"tenderin-api/internal/domain/entities"
	"tenderin-api/internal/domain/ports"
)

type SubscriptionService struct {
	subs ports.SubscriptionRepository
	lpse ports.LPSERepository
}

func NewSubscriptionService(subs ports.SubscriptionRepository, lpse ports.LPSERepository) *SubscriptionService {
	return &SubscriptionService{subs: subs, lpse: lpse}
}

func (s *SubscriptionService) Create(user *entities.User, lpseID uint64) error {
	count, err := s.subs.CountActiveByUser(user.ID)
	if err != nil {
		return apperr.Internal("gagal cek subscription")
	}
	if int(count) >= user.Plan.MaxLPSE {
		return apperr.PaymentRequired("limit lpse tercapai untuk plan saat ini. upgrade untuk tambah lpse")
	}
	if _, err := s.lpse.FindActiveByID(lpseID); err != nil {
		return apperr.NotFound("lpse tidak ditemukan")
	}
	sub := &entities.Subscription{UserID: user.ID, LPSEID: lpseID, Active: true}
	if err := s.subs.Create(sub); err != nil {
		return apperr.Conflict("sudah subscribe lpse ini")
	}
	return nil
}

func (s *SubscriptionService) List(userID uint64) ([]entities.Subscription, error) {
	return s.subs.ListActiveByUser(userID)
}

func (s *SubscriptionService) Delete(userID, id uint64) error {
	ok, err := s.subs.DeactivateByID(userID, id)
	if err != nil {
		return apperr.Internal("gagal hapus subscription")
	}
	if !ok {
		return apperr.NotFound("subscription tidak ditemukan")
	}
	return nil
}
