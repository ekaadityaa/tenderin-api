package ports

import "tenderin-api/internal/domain/entities"

type SubscriptionFilterRepository interface {
	GetBySubscriptionID(subID uint64) (*entities.SubscriptionFilter, error)
	UpsertBySubscriptionID(f *entities.SubscriptionFilter) error
	DeleteBySubscriptionID(subID uint64) error
}
