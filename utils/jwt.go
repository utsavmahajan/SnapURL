package utils

import (
	"errors"
	"time"
	"github.com/golang-jwt/jwt/v5"
	"strings"
	"fmt"
	"net/mail"
)

func IsValidEmail(email string) bool {
	email = strings.TrimSpace(email)
	_, err := mail.ParseAddress(email)
	return err == nil
}

func GenerateToken(email string,userId int64,secretkey string)(string,error){
	if userId < 0 {
		return "", errors.New("User ID Can't be Negative")
	}
	if IsValidEmail(email) == false{
		return "",errors.New("Invalid Email")
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,jwt.MapClaims{
		"email": email,
		"user_id": userId,
		"exp": time.Now().Add(time.Minute * 60).Unix(),
	})
	return token.SignedString([]byte(secretkey))
}

func VerifyToken(authtoken string, secretkey string) (int64, error) {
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