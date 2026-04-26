package service

import (
	"context"
	"time"

	"github.com/neenayal/RediSetGo/internal/repository"
)

type RedisService interface {
	SetKey(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	GetKey(ctx context.Context, key string) (string, error)
}

type redisService struct {
	repo repository.RedisRepository
}

func NewRedisService(repo repository.RedisRepository) RedisService {
	return &redisService{repo: repo}
}

func (s *redisService) SetKey(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return s.repo.Set(ctx, key, value, expiration)
}

func (s *redisService) GetKey(ctx context.Context, key string) (string, error) {
	return s.repo.Get(ctx, key)
}
