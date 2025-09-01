package helper

import (
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"regexp"
	"time"
	"unicode"
)

const _secretKey = "a6e06133-790c-4560-b079-d480851d6c60"

func IsUUIDValid(u string) bool {
	_, err := uuid.Parse(u)
	return err == nil
}

// IsPhoneValid ...
func IsPhoneValid(phone string) bool {
	r := regexp.MustCompile(`^\+998[0-9]{2}[0-9]{7}$`)
	return r.MatchString(phone)
}

// IsLoginValid ...
func IsLoginValid(login string) bool {
	r := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9._]{7,29}$`)
	return r.MatchString(login)
}

func IsPasswordValid(p string) bool {
	var (
		lenPass     = len(p) >= 16
		isUpperCase = false
		isLowerCase = false
		digit       = false
		specific    = false
	)

	for _, char := range p {
		switch {
		case unicode.IsUpper(char):
			isUpperCase = true
		case unicode.IsLower(char):
			isLowerCase = true
		case unicode.IsDigit(char):
			digit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			specific = true
		}
	}

	return lenPass && isUpperCase && isLowerCase && digit && specific
}

func IsEmailValid(e string) bool {
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,4}$`)
	return emailRegex.MatchString(e)
}

func HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(hashedBytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func GenerateActivationLink(userID, baseURL string) (string, string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(60 * time.Second).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(_secretKey))
	if err != nil {
		return "", "", err
	}

	activationURL := baseURL + "/api/v1/auth/activate/" + signedToken
	resendUrl := baseURL + "/api/v1/auth/resend-activation/" + signedToken
	return activationURL, resendUrl, nil
}

func ParseActivationToken(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(_secretKey), nil
	})
	if err != nil {
		return "", fmt.Errorf("invalid token: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if exp, ok := claims["exp"].(float64); ok {
			if time.Now().Unix() > int64(exp) {
				return "", errors.New("token expired")
			}
		}
		if userID, ok := claims["user_id"].(string); ok {
			return userID, nil
		}
		return "", errors.New("user_id not found in token")
	}

	return "", errors.New("invalid token claims")
}

func ResendActivationLink(tokenString, baseURL string) (res map[string]string, err error) {
	token, err := jwt.ParseWithClaims(tokenString, jwt.MapClaims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(_secretKey), nil
	}, jwt.WithoutClaimsValidation())
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if userID, ok := claims["user_id"].(string); ok {
			activationLink, resendUrl, err := GenerateActivationLink(userID, baseURL)
			if err != nil {
				return nil, err
			}
			return map[string]string{
				"activation_url": activationLink,
				"resend_url":     resendUrl,
				"user_id":        userID,
			}, nil
		}
	}
	return nil, errors.New("token is not valid")
}
