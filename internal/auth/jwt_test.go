package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testSecret = "test-secret"

// signToken builds tokens that MakeJWT would never create.
func signToken(t *testing.T, method jwt.SigningMethod, claims jwt.RegisteredClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("signing token: %v", err)
	}
	return token
}

func TestMakeJWT(t *testing.T) {
	userID := uuid.New()

	token, err := MakeJWT(userID, testSecret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT() error = %v", err)
	}

	// Parse directly, so this test doesn't depend on ValidateJWT.
	claims := &jwt.RegisteredClaims{}
	_, err = jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) {
		return []byte(testSecret), nil
	})
	if err != nil {
		t.Fatalf("parsing token: %v", err)
	}

	if claims.Issuer != "chirpy-access" {
		t.Errorf("Issuer = %q, want %q", claims.Issuer, "chirpy-access")
	}
	if claims.Subject != userID.String() {
		t.Errorf("Subject = %q, want %q", claims.Subject, userID)
	}
	if claims.IssuedAt == nil || claims.ExpiresAt == nil {
		t.Fatal("IssuedAt and ExpiresAt must both be set")
	}
	if got := claims.ExpiresAt.Sub(claims.IssuedAt.Time); got != time.Hour {
		t.Errorf("token lifetime = %v, want %v", got, time.Hour)
	}
}

func TestValidateJWT(t *testing.T) {
	userID := uuid.New()

	valid, err := MakeJWT(userID, testSecret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT() error = %v", err)
	}
	expired, err := MakeJWT(userID, testSecret, -time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT() error = %v", err)
	}

	goodClaims := jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		Subject:   userID.String(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
	wrongIssuer := goodClaims
	wrongIssuer.Issuer = "someone-else"
	noExpiry := goodClaims
	noExpiry.ExpiresAt = nil

	tests := []struct {
		name    string
		token   string
		secret  string
		wantID  uuid.UUID
		wantErr error
	}{
		{"valid token", valid, testSecret, userID, nil},
		{"wrong secret", valid, "wrong-secret", uuid.Nil, jwt.ErrTokenSignatureInvalid},
		{"expired token", expired, testSecret, uuid.Nil, jwt.ErrTokenExpired},
		{"malformed token", "not-a-jwt", testSecret, uuid.Nil, jwt.ErrTokenMalformed},
		{"empty token", "", testSecret, uuid.Nil, jwt.ErrTokenMalformed},
		{"wrong issuer", signToken(t, jwt.SigningMethodHS256, wrongIssuer), testSecret, uuid.Nil, jwt.ErrTokenInvalidIssuer},
		{"missing expiry", signToken(t, jwt.SigningMethodHS256, noExpiry), testSecret, uuid.Nil, jwt.ErrTokenRequiredClaimMissing},
		{"wrong algorithm", signToken(t, jwt.SigningMethodHS512, goodClaims), testSecret, uuid.Nil, jwt.ErrTokenSignatureInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotID, err := ValidateJWT(tt.token, tt.secret)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if gotID != tt.wantID {
				t.Errorf("userID = %v, want %v", gotID, tt.wantID)
			}
		})
	}
}

func TestValidateJWT_InvalidUserID(t *testing.T) {
	token := signToken(t, jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		Subject:   "not-a-uuid",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})

	if _, err := ValidateJWT(token, testSecret); err == nil {
		t.Fatal("expected an error for a subject that isn't a UUID")
	}
}
