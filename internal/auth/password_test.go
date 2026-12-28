package auth

import "testing"

func TestHashPassword(t *testing.T) {
	password := "pa$$word"

	hash1, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error: %v", err)
	}
	if hash1 == password {
		t.Error("hash must not equal the plain password")
	}

	// Same password, different salt, so the hashes must differ
	hash2, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error: %v", err)
	}
	if hash1 == hash2 {
		t.Error("expected different hashes for the same password")
	}
}

func TestCheckPasswordHash(t *testing.T) {
	password := "correctPassword123!"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error: %v", err)
	}

	tests := []struct {
		name      string
		password  string
		hash      string
		wantMatch bool
		wantErr   bool
	}{
		{"correct password", password, hash, true, false},
		{"wrong password", "wrongPassword", hash, false, false},
		{"empty password", "", hash, false, false},
		{"invalid hash", password, "not-a-hash", false, true},
		{"empty hash", password, "", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, err := CheckPasswordHash(tt.password, tt.hash)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if match != tt.wantMatch {
				t.Errorf("match = %v, want %v", match, tt.wantMatch)
			}
		})
	}
}
