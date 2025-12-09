package util_test

import (
	"testing"

	"github.com/metratrj/attendance-server/pkg/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndComparePasswordHash(t *testing.T) {
	password := "SecurePassword123!"

	// Generate hash
	hash, err := util.GeneratePasswordHash(password)
	require.NoError(t, err)
	assert.NotEmpty(t, hash)

	// Compare with correct password
	match, err := util.ComparePasswordAndHash(password, hash)
	require.NoError(t, err)
	assert.True(t, match, "Password should match the hash")

	// Compare with incorrect password
	wrongPassword := "WrongPassword123!"
	match, err = util.ComparePasswordAndHash(wrongPassword, hash)
	require.NoError(t, err)
	assert.False(t, match, "Wrong password should not match the hash")

	// Test with empty password
	emptyPassword := ""
	_, err = util.GeneratePasswordHash(emptyPassword)
	assert.Error(t, err, "Should return an error for empty password (or handle it)")
}
