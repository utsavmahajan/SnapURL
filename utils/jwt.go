package utils

import (
	"errors"
	"time"
	"os"
	"github.com/golang-jwt/jwt/v5"
	"strings"
	"fmt"
)

var secretkey string = os.Getenv("SECRETKEY")

func GenerateToken(email string,userId int64)(string,error){
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,jwt.MapClaims{
		"email": email,
		"user_id": userId,
		"exp": time.Now().Add(time.Minute * 60).Unix(),
	})
	return token.SignedString([]byte(secretkey))
}

func VerifyToken(authtoken string) (int64, error) {
	token := strings.TrimPrefix(authtoken, "Bearer ")
	if token == authtoken || token == "" {
		return 0, errors.New("missing or malformed authorization header")
	}
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (any, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, errors.New("Unexpected Signing Error")
		}
		return []byte(secretkey), nil
	})

	if err != nil {
		return 0, fmt.Errorf("parse token: %w", err)
	}

	tokenIsValid := parsedToken.Valid
	if !tokenIsValid {
		return 0, errors.New("Invalid Token!")
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("Invalid Token Claims")
	}

	userIdValue, exists := claims["user_id"]
	if !exists {
		return 0, errors.New("User ID missing from token claims")
	}

	userIdFloat, ok := userIdValue.(float64)
	if !ok {
		return 0, errors.New("User ID format is invalid")
	}

	return int64(userIdFloat), nil
}