package auth

import (
	"testing"
	"time"
)

func TestSignAndParseJWT(t *testing.T) {
	secret := []byte("test-secret-key-min-32-chars!!")
	token, err := SignJWT(secret, 42, "alice", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ParseJWT(secret, token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != 42 || claims.Username != "alice" {
		t.Fatalf("claims: %+v", claims)
	}
}

func TestParseJWT_Invalid(t *testing.T) {
	_, err := ParseJWT([]byte("secret"), "not-a-jwt")
	if err == nil {
		t.Fatal("expected error")
	}
}
