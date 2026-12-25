package security

import "testing"

func TestArgon2Hasher_HashAndVerify(t *testing.T) {
	hasher := NewArgon2Hasher()
	password := "StrongPassword123!"

	hash, err := hasher.Hash(password)
	if err != nil {
		t.Fatalf("Hash() failed: %v", err)
	}

	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{
			name:     "correct password",
			password: password,
			want:     true,
		},
		{
			name:     "incorrect password",
			password: "WrongPassword123!",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := hasher.Verify(tt.password, hash)
			if err != nil {
				t.Fatalf("Verify() failed: %v", err)
			}

			if got != tt.want {
				t.Errorf("Verify() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestArgon2Hasher_UniqueSalt(t *testing.T) {
	hasher := NewArgon2Hasher()
	password := "StrongPassword123!"

	first, err := hasher.Hash(password)
	if err != nil {
		t.Fatal(err)
	}

	second, err := hasher.Hash(password)
	if err != nil {
		t.Fatal(err)
	}

	if first == second {
		t.Fatal("hashes of the same password must differ")
	}
}

func TestArgon2Hasher_InvalidHash(t *testing.T) {
	hasher := NewArgon2Hasher()

	_, err := hasher.Verify("password", "invalid-hash")
	if err == nil {
		t.Fatal("expected an error for invalid hash format")
	}
}
