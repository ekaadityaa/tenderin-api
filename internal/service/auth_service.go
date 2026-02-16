package service

import (
	"crypto/rand"
	"encoding/base64"
	"time"

	apperr "tenderin-api/internal/core/errors"
	"tenderin-api/internal/core/jwt"
	"tenderin-api/internal/core/utils"
	"tenderin-api/internal/domain/entities"
	"tenderin-api/internal/domain/ports"
)

type AuthService struct {
	users   ports.UserRepository
	plans   ports.PlanRepository
	refresh ports.RefreshTokenRepository
	j       *jwt.JWT
}

func NewAuthService(users ports.UserRepository, plans ports.PlanRepository, refresh ports.RefreshTokenRepository, j *jwt.JWT) *AuthService {
	return &AuthService{users: users, plans: plans, refresh: refresh, j: j}
}

type AuthTokens struct {
	AccessToken  string      `json:"access_token"`
	ExpiresIn    int         `json:"expires_in"`
	RefreshToken string      `json:"refresh_token"`
	User         interface{} `json:"user"`
}

func (s *AuthService) Register(name, email, password string) error {
	free, err := s.plans.FindByCode("free")
	if err != nil {
		return apperr.Internal("plan free tidak ditemukan")
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return apperr.Internal("gagal hash password")
	}
	u := &entities.User{
		Name:         name,
		Email:        email,
		PasswordHash: hash,
		PlanID:       free.ID,
		Active:       true,
	}
	if err := s.users.Create(u); err != nil {
		return apperr.Conflict("email sudah terdaftar")
	}
	return nil
}

func (s *AuthService) Login(email, password, ua, ip string) (*AuthTokens, error) {
	u, err := s.users.FindByEmailActive(email)
	if err != nil || u == nil {
		return nil, apperr.Unauthorized("email/password salah")
	}
	if !utils.CheckPassword(u.PasswordHash, password) {
		return nil, apperr.Unauthorized("email/password salah")
	}

	access, exp, err := s.j.SignAccess(u.ID, u.Plan.Code)
	if err != nil {
		return nil, apperr.Internal("gagal sign token")
	}

	plain, hash, err := newRefresh()
	if err != nil {
		return nil, apperr.Internal("gagal buat refresh token")
	}

	var uaPtr *string
	if ua != "" {
		uaPtr = &ua
	}
	var ipPtr *string
	if ip != "" {
		ipPtr = &ip
	}

	rt := &entities.RefreshToken{
		UserID:     u.ID,
		TokenHash:  hash,
		ExpiresAt:  time.Now().Add(s.j.RefreshTTL()),
		DeviceInfo: uaPtr,
		IP:         ipPtr,
	}
	if err := s.refresh.Create(rt); err != nil {
		return nil, apperr.Internal("gagal simpan refresh token")
	}

	return &AuthTokens{
		AccessToken:  access,
		ExpiresIn:    int(time.Until(exp).Seconds()),
		RefreshToken: plain,
		User:         map[string]any{"id": u.ID, "name": u.Name, "email": u.Email, "plan": u.Plan.Code},
	}, nil
}

func (s *AuthService) Refresh(refreshPlain, ua, ip string) (*AuthTokens, error) {
	hash := utils.SHA256Hex(refreshPlain)
	rt, err := s.refresh.FindValidByHash(hash)
	if err != nil || rt == nil {
		return nil, apperr.Unauthorized("refresh token tidak valid")
	}

	if err := s.refresh.Revoke(rt.ID); err != nil {
		return nil, apperr.Internal("gagal rotate token")
	}

	u, err := s.users.FindByIDActive(rt.UserID)
	if err != nil || u == nil {
		return nil, apperr.Unauthorized("user tidak ditemukan")
	}

	access, exp, err := s.j.SignAccess(u.ID, u.Plan.Code)
	if err != nil {
		return nil, apperr.Internal("gagal sign token")
	}

	plain, newHash, err := newRefresh()
	if err != nil {
		return nil, apperr.Internal("gagal buat refresh token")
	}

	var uaPtr *string
	if ua != "" {
		uaPtr = &ua
	}
	var ipPtr *string
	if ip != "" {
		ipPtr = &ip
	}

	newRT := &entities.RefreshToken{
		UserID:     u.ID,
		TokenHash:  newHash,
		ExpiresAt:  time.Now().Add(s.j.RefreshTTL()),
		DeviceInfo: uaPtr,
		IP:         ipPtr,
	}
	if err := s.refresh.Create(newRT); err != nil {
		return nil, apperr.Internal("gagal simpan refresh token")
	}

	return &AuthTokens{
		AccessToken:  access,
		ExpiresIn:    int(time.Until(exp).Seconds()),
		RefreshToken: plain,
		User:         map[string]any{"id": u.ID, "name": u.Name, "email": u.Email, "plan": u.Plan.Code},
	}, nil
}

func (s *AuthService) Logout(refreshPlain string) error {
	hash := utils.SHA256Hex(refreshPlain)
	rt, err := s.refresh.FindValidByHash(hash)
	if err != nil || rt == nil {
		return apperr.BadRequest("refresh token tidak ditemukan")
	}
	if err := s.refresh.Revoke(rt.ID); err != nil {
		return apperr.Internal("gagal logout")
	}
	return nil
}

func newRefresh() (plain string, hash string, err error) {
	b := make([]byte, 48)
	if _, err = rand.Read(b); err != nil {
		return "", "", err
	}
	plain = base64.RawURLEncoding.EncodeToString(b)
	hash = utils.SHA256Hex(plain)
	return plain, hash, nil
}
