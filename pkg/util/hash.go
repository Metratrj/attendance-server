// Package util provides general utility functions.
package util

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// GeneratePasswordHash creates an Argon2id hash of the password.
// It generates a new random salt for each hash.
// The returned string is the full encoded hash, including parameters and salt.
func GeneratePasswordHash(password string) (string, error) {
	if password == "" {
		return "", fmt.Errorf("password cannot be empty")
	}

	// Generate a random salt
	salt := make([]byte, 16) // 16 bytes is a good size for Argon2 salt
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate random salt: %w", err)
	}

	// Argon2id parameters (recommended values)
	// time = 1 (number of iterations)
	// memory = 64 * 1024 KB = 64 MB
	// threads = 4 (degree of parallelism)
	// keyLen = 32 (length of the derived key)
	time := uint32(1)
	memory := uint32(64 * 1024)
	threads := uint8(4)
	keyLen := uint32(32)

	hash := argon2.IDKey([]byte(password), salt, time, memory, threads, keyLen)

	// Encode the hash and salt along with the Argon2 parameters into a single string
	// Format: $argon2id$v=19$m=65536,t=1,p=4$salt_base64$hash_base64
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encodedHash := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memory, time, threads, b64Salt, b64Hash)

	return encodedHash, nil
}

// ComparePasswordAndHash compares a plaintext password with a stored Argon2id hash.
// It parses the salt and parameters from the stored hash string to re-compute the hash
// and performs a constant-time comparison.
func ComparePasswordAndHash(password, encodedHash string) (bool, error) {
	if password == "" {
		return false, fmt.Errorf("password cannot be empty for comparison")
	}

	// Parse the encoded hash to extract parameters, salt, and hash
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false, fmt.Errorf("invalid encoded hash format")
	}
	// Check for Argon2id prefix
	if parts[1] != "argon2id" {
		return false, fmt.Errorf("unsupported hash algorithm: %s", parts[1])
	}
	// Verify Argon2 version
	var version int
	_, err := fmt.Sscanf(parts[2], "v=%d", &version)
	if err != nil || version != argon2.Version {
		return false, fmt.Errorf("unsupported argon2 version or parse error: %v", err)
	}

	var memory, time uint32
	var threads uint8
	_, err = fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads)
	if err != nil {
		return false, fmt.Errorf("failed to parse argon2 parameters: %w", err)
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, fmt.Errorf("failed to decode salt from hash: %w", err)
	}
	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, fmt.Errorf("failed to decode hash part: %w", err)
	}

	// Re-generate the hash with the provided password, extracted salt, and parameters
	recomputedHash := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(len(hash)))

	// Compare the recomputed hash with the stored hash using constant-time comparison
	if subtle.ConstantTimeCompare(hash, recomputedHash) == 1 {
		return true, nil
	}
	return false, nil
}
