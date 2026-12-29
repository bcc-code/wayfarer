package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bcc-media/wayfarer/internal/graph/api/model"
	"github.com/bcc-media/wayfarer/internal/services/bulk"
)

func TestAddUsersToProjectParams(t *testing.T) {
	type target = model.AddUsersToProjectTargetInput

	valid := map[string]struct {
		target target
		want   bulk.BulkAddUsersToProjectParams
	}{
		"all":        {target{All: ptrTo(true)}, bulk.BulkAddUsersToProjectParams{}},
		"range":      {target{MinAge: ptrTo(13), MaxAge: ptrTo(17)}, bulk.BulkAddUsersToProjectParams{MinAge: ptrTo(int32(13)), MaxAge: ptrTo(int32(17))}},
		"single age": {target{MinAge: ptrTo(13), MaxAge: ptrTo(13)}, bulk.BulkAddUsersToProjectParams{MinAge: ptrTo(int32(13)), MaxAge: ptrTo(int32(13))}},
		"only min":   {target{All: ptrTo(false), MinAge: ptrTo(18)}, bulk.BulkAddUsersToProjectParams{MinAge: ptrTo(int32(18))}},
		"only max":   {target{MaxAge: ptrTo(0)}, bulk.BulkAddUsersToProjectParams{MaxAge: ptrTo(int32(0))}},
	}
	for name, tt := range valid {
		t.Run(name, func(t *testing.T) {
			got, err := addUsersToProjectParams("PR1", tt.target)
			require.NoError(t, err)
			tt.want.ProjectID = "PR1"
			assert.Equal(t, tt.want, got)
		})
	}

	invalid := map[string]target{
		"empty target must not mean everyone": {},
		"all false without ages":              {All: ptrTo(false)},
		"all with an age":                     {All: ptrTo(true), MinAge: ptrTo(13)},
		"reversed range":                      {MinAge: ptrTo(18), MaxAge: ptrTo(13)},
		"negative age":                        {MinAge: ptrTo(-1)},
		"age too high":                        {MaxAge: ptrTo(maxTargetAge + 1)},
	}
	for name, tt := range invalid {
		t.Run(name, func(t *testing.T) {
			_, err := addUsersToProjectParams("PR1", tt)
			assert.Error(t, err)
		})
	}
}
