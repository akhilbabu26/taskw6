package utils

import (
	"time"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecretKey = []byte("seceretKey")

type Claims struct{
	Name string
	Role string
	jwt.RegisteredClaims // It is used to include common metadata fields in a JWT token such as issuer, subject, expiration time, etc.
}

func GenerateToken(name, role string)(string, error){
	claims := Claims{
		Name: name,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtSecretKey)
}

func ValidateToken(tokenStr string)(*Claims, error){
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func (token *jwt.Token)(interface{}, error){
		return jwtSecretKey, nil
	})

	if err != nil{
		return nil, err
	}

	claims := token.Claims.(*Claims)

	return claims, nil
}