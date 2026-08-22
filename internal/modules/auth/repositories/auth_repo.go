package repositories

import (
	"profas/pkg/redis"

	_redis "github.com/redis/go-redis/v9"
)

type AuthRepository struct {
	DB *_redis.Client
}

// AuthModel ...
type AuthModel struct{}

func New() *AuthRepository {
	return &AuthRepository{
		DB: redis.GetRedis(),
	}
}

func (authRepository *AuthRepository) Create(auth AuthModel) AuthModel {
	var newAuth AuthModel

	// authRepository.DB.Create(&auth).Scan(&newAuth)

	return newAuth
}
