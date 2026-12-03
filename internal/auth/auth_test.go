package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHashPassword(t *testing.T) {
	password := "password"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Error hashing password: %v", err)
	}
	if hash == "" {
		t.Fatalf("Hash is empty")
	}
}

func TestCheckPasswordHash(t *testing.T) {
	password := "pas$%^word"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Error hashing password: %v", err)
	}
	valid, err := CheckPasswordHash(password, hash)
	if err != nil {
		t.Fatalf("Error checking password hash: %v", err)
	}
	if !valid {
		t.Fatalf("Password hash is not valid")
	}
	valid, err = CheckPasswordHash("wrongpassword", hash)
	if err != nil {
		t.Fatalf("Error checking password hash: %v", err)
	}
	if valid {
		t.Fatalf("Password hash is valid")
	}
}

func TestMakeJWT(t *testing.T) {
	userID := uuid.New()
	token, err := MakeJWT(userID, "testsecret", 1*time.Hour)
	if err != nil {
		t.Fatalf("Error making JWT: %v", err)
	}
	if token == "" {
		t.Fatalf("Token is empty")
	}
}

func TestValidateJWT(t *testing.T) {
	userID := uuid.New()
	token, err := MakeJWT(userID, "testsecret", 1*time.Hour)
	if err != nil {
		t.Fatalf("Error making JWT: %v", err)
	}
	validatedUserID, err := ValidateJWT(token, "testsecret")
	if err != nil {
		t.Fatalf("Error validating JWT: %v", err)
	}
	if validatedUserID != userID {
		t.Fatalf("User ID is not valid")
	}
}

func TestExpirationError(t *testing.T) {
	userID := uuid.New()
	token, err := MakeJWT(userID, "testsecret", 1*time.Second)
	if err != nil {
		t.Fatalf("Error making JWT: %v", err)
	}
	time.Sleep(2 * time.Second)
	_, err = ValidateJWT(token, "testsecret")
	if err == nil {
		t.Fatalf("JWT is still valid after expiration")
	}
	if !strings.Contains(err.Error(), "token is expired") {
		t.Fatalf("Error is not as expected: %v", err.Error())
	}
}
