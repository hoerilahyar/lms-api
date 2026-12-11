package middleware

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestParseAccessToken(t *testing.T) {
	secret := []byte("test-secret")
	sign := func(userID uint64, ttl time.Duration, key []byte) string {
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, AccessClaims{
			UserID: userID,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			},
		}).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}

	cases := []struct {
		name  string
		token string
		valid bool
	}{
		{"valid", sign(1, time.Hour, secret), true},
		{"expired", sign(1, -time.Hour, secret), false},
		{"wrong key", sign(1, time.Hour, []byte("other")), false},
		{"no user", sign(0, time.Hour, secret), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseAccessToken(tc.token, secret)
			if (err == nil) != tc.valid {
				t.Fatalf("valid = %v, err = %v", tc.valid, err)
			}
		})
	}
}
