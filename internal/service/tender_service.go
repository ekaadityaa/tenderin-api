package service

import (
	"fmt"
	"strings"

	apperr "tenderin-api/internal/core/errors"
	"tenderin-api/internal/domain/entities"
	"tenderin-api/internal/domain/ports"
)

type TenderService struct {
	tenders ports.TenderRepository
	subs    ports.SubscriptionRepository
}

func NewTenderService(t ports.TenderRepository, s ports.SubscriptionRepository) *TenderService {
	return &TenderService{tenders: t, subs: s}
}

func (s *TenderService) List(user *entities.User, q ports.TenderQuery) ([]entities.Tender, error) {
	if strings.TrimSpace(q.JenisPengadaan) != "" && !user.Plan.AllowFilterJenisPengadaan {
		return nil, apperr.Forbidden("filter jenis_pengadaan hanya tersedia di plan STARTER")
	}

	subs, err := s.subs.ListActiveByUser(user.ID)
	if err != nil {
		return nil, apperr.Internal("gagal ambil subscription")
	}
	allowed := make([]string, 0, len(subs))
	for _, it := range subs {
		if it.LPSE.Daerah != "" {
			allowed = append(allowed, it.LPSE.Daerah)
		}
	}
	if len(allowed) == 0 {
		return []entities.Tender{}, nil
	}

	items, err := s.tenders.ListByDaerahWithQuery(allowed, q)
	if err != nil {
		fmt.Println("ERR_TENDER_QUERY:", err) // sementara
		return nil, apperr.Internal("gagal ambil data tender")
	}
	return items, nil
}
