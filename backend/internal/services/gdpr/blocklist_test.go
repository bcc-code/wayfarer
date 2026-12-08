package gdpr

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestErasedUsers(t *testing.T) {
	ctx := context.Background()
	dbIDs := []string{"USA"}
	var loadErr error
	e := NewErasedUsers(func(context.Context) ([]string, error) { return dbIDs, loadErr })

	assert.False(t, e.Contains("USA"), "empty before first reload")

	require.NoError(t, e.Reload(ctx))
	assert.True(t, e.Contains("USA"))

	e.Add("USB")
	assert.True(t, e.Contains("USB"))
	assert.True(t, e.Contains("USA"), "add keeps existing ids")

	loadErr = errors.New("db down")
	assert.Error(t, e.Reload(ctx))
	assert.True(t, e.Contains("USB"), "failed reload keeps the set")

	loadErr = nil
	dbIDs = []string{"USA", "USB"}
	require.NoError(t, e.Reload(ctx))
	assert.True(t, e.Contains("USB"))
	assert.False(t, e.Contains("USC"))
}

func TestErasedUsers_NilSafe(t *testing.T) {
	var e *ErasedUsers
	assert.False(t, e.Contains("USA"))
	e.Add("USA") // must not panic
}
