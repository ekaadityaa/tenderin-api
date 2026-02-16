package ports

import "tenderin-api/internal/domain/entities"

type UserRepository interface {
	Create(u *entities.User) error
	FindByEmailActive(email string) (*entities.User, error)
	FindByIDActive(id uint64) (*entities.User, error)
}

type PlanRepository interface {
	List() ([]entities.Plan, error)
	FindByCode(code string) (*entities.Plan, error)
}

type RefreshTokenRepository interface {
	Create(rt *entities.RefreshToken) error
	FindValidByHash(hash string) (*entities.RefreshToken, error)
	Revoke(id uint64) error
}

type LPSERepository interface {
	ListActive() ([]entities.LPSESource, error)
	FindActiveByID(id uint64) (*entities.LPSESource, error)
}

type SubscriptionRepository interface {
	CountActiveByUser(userID uint64) (int64, error)
	Create(sub *entities.Subscription) error
	ListActiveByUser(userID uint64) ([]entities.Subscription, error)
	DeactivateByID(userID, id uint64) (bool, error)
	GetByID(id uint64) (*entities.Subscription, error)
}

type FilterRepository interface {
	GetByUser(userID uint64) (*entities.UserFilter, error)
	Upsert(f *entities.UserFilter) error
}

type TenderQuery struct {
	Q               string
	Daerah          string
	JenisPengadaan  string
	MetodePengadaan string
	Tahapan         string
	MinHPS          *float64
	MaxHPS          *float64
	MinPagu         *float64
	MaxPagu         *float64
	TahunAnggaran   *int
	Limit           int
}

type TenderRepository interface {
	ListByDaerahWithQuery(allowedDaerah []string, q TenderQuery) ([]entities.Tender, error)
}
