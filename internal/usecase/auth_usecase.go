package usecase

import(
	"errors"
	"task/internal/domain"
)

type AuthUsecase struct{}

func NewAuthUsecase() *AuthUsecase{
	return &AuthUsecase{}
}

var users = []domain.User{
	{Name: "admin", Password: "123", Role: "admin"},
	{Name: "manager", Password: "123", Role: "manager"},
	{Name: "user", Password: "123", Role: "user"},
}

func (u *AuthUsecase) Login(username, password string)(*domain.User, error){
	for _, user := range users{
		if user.Name== username && user.Password == password{
			return &user, nil
		}
	}

	return nil, errors.New("invalid credentials")
}