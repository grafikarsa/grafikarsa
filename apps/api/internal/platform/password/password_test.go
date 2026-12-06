package password

import (
	"strings"
	"testing"
)

func TestHashVerify(t *testing.T) {
	const plain = "kata-sandi-uji"

	encoded, err := Hash(plain)
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("Hash() = %q, want Argon2id PHC prefix", encoded)
	}

	ok, err := Verify(plain, encoded)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if !ok {
		t.Fatal("Verify() = false, want true for the original password")
	}
}

func TestVerifyWrongPassword(t *testing.T) {
	encoded, err := Hash("kata-sandi-benar")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	ok, err := Verify("kata-sandi-salah", encoded)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if ok {
		t.Fatal("Verify() = true, want false for a wrong password")
	}
}

func TestHashUsesRandomSalt(t *testing.T) {
	const plain = "kata-sandi-sama"

	first, err := Hash(plain)
	if err != nil {
		t.Fatalf("Hash() first error = %v", err)
	}
	second, err := Hash(plain)
	if err != nil {
		t.Fatalf("Hash() second error = %v", err)
	}
	if first == second {
		t.Fatal("Hash() returned identical hashes, want different salts")
	}

	for _, encoded := range []string{first, second} {
		ok, err := Verify(plain, encoded)
		if err != nil {
			t.Fatalf("Verify() error = %v", err)
		}
		if !ok {
			t.Fatalf("Verify() = false for hash %q", encoded)
		}
	}
}

func TestVerifyRejectsMalformedHash(t *testing.T) {
	valid, err := Hash("kata-sandi-uji")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	parts := strings.Split(valid, "$")

	withPart := func(index int, value string) string {
		clone := append([]string(nil), parts...)
		clone[index] = value
		return strings.Join(clone, "$")
	}

	tests := map[string]string{
		"kosong":           "",
		"bukan phc":        "bukan-hash",
		"algoritma lain":   strings.Replace(valid, "$argon2id$", "$argon2i$", 1),
		"versi lain":       strings.Replace(valid, "$v=19$", "$v=16$", 1),
		"parameter rusak":  strings.Replace(valid, "m=19456", "m=banyak", 1),
		"parameter kurang": strings.Replace(valid, ",t=2", "", 1),
		"salt rusak":       withPart(4, "bukan-base64!"),
		"hash rusak":       withPart(5, "bukan-base64!"),
		"bagian kurang":    strings.Join(parts[:5], "$"),
	}

	for name, encoded := range tests {
		t.Run(name, func(t *testing.T) {
			ok, err := Verify("kata-sandi-uji", encoded)
			if err == nil {
				t.Fatalf("Verify(%q) error = nil, want ErrInvalidHash", encoded)
			}
			if ok {
				t.Fatalf("Verify(%q) = true, want false", encoded)
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	for i := 0; i < 20; i++ {
		got, err := Generate(16)
		if err != nil {
			t.Fatalf("Generate(16) error = %v", err)
		}
		if len(got) != 16 {
			t.Fatalf("Generate(16) length = %d, want 16", len(got))
		}
		for _, r := range got {
			if !strings.ContainsRune(alphabet, r) {
				t.Fatalf("Generate(16) = %q contains %q outside the alphabet", got, r)
			}
		}
	}
}

func TestGenerateRejectsNonPositiveLength(t *testing.T) {
	if _, err := Generate(0); err == nil {
		t.Fatal("Generate(0) error = nil, want an error")
	}
}
