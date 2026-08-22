package services

import (
	authRepository "profas/internal/modules/user/repositories"
)

type AuthServiceInterface interface {
	DeleteAuth(givenUUID string) (int64, error)
}

type AuthService struct {
	authRepository authRepository.UserRepositoryInterface
}

func New() *AuthService {
	return &AuthService{
		authRepository: authRepository.New(),
	}
}

func (AuthService *AuthService) DeleteAuth(givenUUID string) (int64, error) {
	// deleted, err := AuthService..GetRedis().Del(givenUUID).Result()
	// if err != nil {
	// 	return 0, err
	// }

	return 0, nil
	// deleted, err := db.GetRedis().Del(givenUUID).Result()
	// if err != nil {
	// 	return 0, err
	// }
	// return deleted, nil
}

// // DeleteAuth ...
// func (m AuthModel) DeleteAuth(givenUUID string) (int64, error) {
// 	deleted, err := db.GetRedis().Del(givenUUID).Result()
// 	if err != nil {
// 		return 0, err
// 	}
// 	return deleted, nil
// }
