package updater_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gofman5/poe2-luxury-helper/internal/adapters/updater"
)

func TestUpdater_DevBuildSkipsRemoteCheck(t *testing.T) {
	u, err := updater.New("GofMan5/poe2-luxury-helper", "dev")
	require.NoError(t, err)
	rel, found, err := u.Check(context.Background())
	require.NoError(t, err)
	assert.False(t, found)
	assert.Nil(t, rel)
}
