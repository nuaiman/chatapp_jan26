package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtKey []byte

func InitJWT(key string) {
	jwtKey = []byte(key)
}

type CustomClaims struct {
	UserID   int64  `json:"user_id"`
	Name     string `json:"name"`
	Platform string `json:"X-Platform"`
	jwt.RegisteredClaims
}

func GenerateJWT(userID int64, name, platform string) (string, error) {
	if len(jwtKey) == 0 {
		return "", errors.New("jwt key not initialized")
	}

	if platform != "web" && platform != "mobile" {
		return "", errors.New("invalid platform for token")
	}

	claims := &CustomClaims{
		UserID:   userID,
		Name:     name,
		Platform: platform,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   fmt.Sprint(userID),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}

func VerifyJWT(tokenStr string) (int64, string, string, error) {
	if len(jwtKey) == 0 {
		return 0, "", "", errors.New("jwt key not initialized")
	}

	token, err := jwt.ParseWithClaims(
		tokenStr,
		&CustomClaims{},
		func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return jwtKey, nil
		},
	)
	if err != nil {
		return 0, "", "", err
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok {
		return 0, "", "", errors.New("invalid claims type")
	}

	if claims.UserID == 0 || claims.Name == "" {
		return 0, "", "", errors.New("invalid user claims")
	}

	if claims.Platform != "web" && claims.Platform != "mobile" {
		return 0, "", "", errors.New("invalid platform claim")
	}

	return claims.UserID, claims.Name, claims.Platform, nil
}
