package auth

import (
	"fmt"
	"time"
	"os"
	"github.com/golang-jwt/jwt/v5"
)

func getSecretKey() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET_KEY environment variable is not set")
	}
	return []byte(secret), nil
}



func CreateToken(username string) (string, error) {
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, 
        jwt.MapClaims{ 
        "username": username, 
        "exp": time.Now().Add(time.Hour * 24).Unix(), 
        })

		secretKey, err := getSecretKey() // Get the secret key
	if err != nil {
		return "", fmt.Errorf("failed to get secret key: %w", err)
	}

    tokenString, err := token.SignedString(secretKey)
    if err != nil {
    return "", err
    }

 return tokenString, nil
}

func VerifyTokenAndGetUsername(tokenString string) (string, error) {
	
	
	secretKey, err := getSecretKey() // Get the secret key
	if err != nil {
		return "", fmt.Errorf("failed to get secret key: %w", err)
	}
	
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		return "", fmt.Errorf("error parsing token: %w", err)
	}

	if !token.Valid {
		return "", fmt.Errorf("invalid token")
	}

	// Extract claims and check for username
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("invalid token claims")
	}

	username, ok := claims["username"].(string)
	if !ok || username == "" {
		return "", fmt.Errorf("username not found in token")
	}

	return username, nil
}