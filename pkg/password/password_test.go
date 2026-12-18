package password_test

import (
	"testing"

	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/password"
	"github.com/stretchr/testify/assert"
)

func TestPasswordHashAndCompare(t *testing.T) {
	hash, err := password.Hash("SecretPass123!")
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)

	assert.NoError(t, password.Compare(hash, "SecretPass123!"))
	assert.ErrorIs(t, password.Compare(hash, "wrong"), password.ErrPasswordMismatch)
}
