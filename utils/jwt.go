package utils

import (
	"github.com/golang-jwt/jwt/v5"
	"time"
)

type AccessToken struct{
	ScrectKey string 
	TimeLimit time.Duration
}



type JWTConfig struct{
	AccessToken
}

func GenereteAccessToken(s string, time time.Duration) *AccessToken{
	claime := jwt.NewWithClaims(jwt.SigningMethodHS256, &jwt.MapClaims{
		
	})
}