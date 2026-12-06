// Package password hashes and verifies user passwords with Argon2id and
// generates random temporary passwords.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	memory       = 19456 // KiB
	iterations   = 2
	parallelism  = 1
	saltLength   = 16
	keyLength    = 32
	maxKeyLength = 1024

	// alphabet excludes characters that are easy to confuse: I, l, O, and 0.
	alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
)

// ErrInvalidHash reports an encoded hash that is malformed or unsupported.
var ErrInvalidHash = errors.New("password: invalid hash")

// Hash returns the Argon2id PHC-encoded hash of plain with a random salt.
//
// Format: $argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>, with salt and hash in
// unpadded standard base64.
func Hash(plain string) (string, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("read random salt: %w", err)
	}

	key := argon2.IDKey([]byte(plain), salt, iterations, memory, parallelism, keyLength)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		memory,
		iterations,
		parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// Verify reports whether plain matches the PHC-encoded Argon2id hash. The
// Argon2 parameters are read from encoded, not from the constants above. A
// malformed or unsupported encoded hash returns ErrInvalidHash.
func Verify(plain, encoded string) (bool, error) {
	params, salt, want, err := decode(encoded)
	if err != nil {
		return false, err
	}

	got := argon2.IDKey([]byte(plain), salt, params.iterations, params.memory, params.parallelism, uint32(len(want))) //nolint:gosec // want length is bounded by maxKeyLength

	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

// Generate returns a random password of length characters taken from an
// alphabet without visually ambiguous characters. Rejected sampling avoids
// modulo bias.
func Generate(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("password: length must be positive, got %d", length)
	}

	// Largest multiple of len(alphabet) that fits in a byte; bytes at or above
	// it are rejected so every character is equally likely.
	limit := len(alphabet) * (256 / len(alphabet))

	out := make([]byte, 0, length)
	buf := make([]byte, length)
	for len(out) < length {
		if _, err := rand.Read(buf); err != nil {
			return "", fmt.Errorf("read random bytes: %w", err)
		}
		for _, b := range buf {
			if int(b) >= limit {
				continue
			}
			out = append(out, alphabet[int(b)%len(alphabet)])
			if len(out) == length {
				break
			}
		}
	}

	return string(out), nil
}

type params struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
}

func decode(encoded string) (params, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return params{}, nil, nil, ErrInvalidHash
	}

	version, err := parseUint32(parts[2], "v=")
	if err != nil || version != argon2.Version {
		return params{}, nil, nil, ErrInvalidHash
	}

	p, err := decodeParams(parts[3])
	if err != nil {
		return params{}, nil, nil, err
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 8 {
		return params{}, nil, nil, ErrInvalidHash
	}

	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(key) < 16 || len(key) > maxKeyLength {
		return params{}, nil, nil, ErrInvalidHash
	}

	return p, salt, key, nil
}

func decodeParams(encoded string) (params, error) {
	var p params
	var haveMemory, haveIterations, haveParallelism bool

	parts := strings.Split(encoded, ",")
	if len(parts) != 3 {
		return params{}, ErrInvalidHash
	}

	for _, part := range parts {
		switch {
		case strings.HasPrefix(part, "m="):
			value, err := parseUint32(part, "m=")
			if err != nil {
				return params{}, ErrInvalidHash
			}
			p.memory = value
			haveMemory = true
		case strings.HasPrefix(part, "t="):
			value, err := parseUint32(part, "t=")
			if err != nil {
				return params{}, ErrInvalidHash
			}
			p.iterations = value
			haveIterations = true
		case strings.HasPrefix(part, "p="):
			value, err := parseUint8(part, "p=")
			if err != nil {
				return params{}, ErrInvalidHash
			}
			p.parallelism = value
			haveParallelism = true
		default:
			return params{}, ErrInvalidHash
		}
	}

	if !haveMemory || !haveIterations || !haveParallelism {
		return params{}, ErrInvalidHash
	}
	if p.memory < 8*uint32(p.parallelism) || p.iterations < 1 || p.parallelism < 1 {
		return params{}, ErrInvalidHash
	}

	return p, nil
}

func parseUint(s, prefix string, bits int) (uint64, error) {
	value, ok := strings.CutPrefix(s, prefix)
	if !ok {
		return 0, ErrInvalidHash
	}
	return strconv.ParseUint(value, 10, bits)
}

func parseUint32(s, prefix string) (uint32, error) {
	value, err := parseUint(s, prefix, 32)
	if err != nil {
		return 0, err
	}
	return uint32(value), nil //nolint:gosec // bitSize 32 bounds the value to uint32
}

func parseUint8(s, prefix string) (uint8, error) {
	value, err := parseUint(s, prefix, 8)
	if err != nil {
		return 0, err
	}
	return uint8(value), nil //nolint:gosec // bitSize 8 bounds the value to uint8
}
