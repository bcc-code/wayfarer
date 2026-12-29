package cache

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInvalidateSessionGrantMembers_DropsOnlyNamedLists(t *testing.T) {
	c, err := NewCacheWithRegistry(DefaultConfig())
	require.NoError(t, err)
	defer c.Close()

	dropped := []string{
		UserIDsInProjectKey("PR1"),
		UserIDsByTeamKey("TM1"),
		UserIDsByTeamKey("TM2"),
		UserIDsBySuperTeamKey("ST1"),
		UserIDsByChurchInProjectKey("CH1", "PR1"),
	}
	kept := []string{
		UserIDsInProjectKey("PR2"),
		UserIDsByTeamKey("TM3"),
		UserIDsBySuperTeamKey("ST2"),
		UserIDsByChurchInProjectKey("CH2", "PR1"),
		UserIDsByChurchInProjectKey("CH1", "PR2"),
		UserQuizSessionAccessKey("US1", "PR1"),
	}
	for _, k := range append(append([]string{}, dropped...), kept...) {
		c.Set(k, []string{"US1"})
	}
	c.Wait()

	c.InvalidateSessionGrantMembers("PR1", []string{"TM1", "TM2"}, []string{"ST1"}, []string{"CH1"})
	c.Wait()

	for _, k := range dropped {
		_, ok := c.Get(k)
		assert.False(t, ok, "%s should be dropped", k)
	}
	for _, k := range kept {
		_, ok := c.Get(k)
		assert.True(t, ok, "%s should be kept", k)
	}
}
