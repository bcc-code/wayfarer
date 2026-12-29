package api

import (
	"context"
	"fmt"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/graph/api/model"
	"github.com/bcc-media/wayfarer/internal/services/bulk"
)

// countUsersToAddToProject counts the users an add-users job would add.
func (r *Resolver) countUsersToAddToProject(ctx context.Context, params bulk.BulkAddUsersToProjectParams) (int, error) {
	count, err := r.DB.Queries.CountUsersToAddToProject(ctx, sqlc.CountUsersToAddToProjectParams{
		Projectid: params.ProjectID,
		Minage:    params.MinAge,
		Maxage:    params.MaxAge,
	})
	if err != nil {
		return 0, fmt.Errorf("failed to count users to add: %w", err)
	}
	return int(count), nil
}

// maxTargetAge bounds the ages an admin can ask for.
const maxTargetAge = 150

// addUsersToProjectParams validates the target and converts it to job params.
// Adding everyone has to be asked for with `all`, so that an empty target is an
// error instead of the whole user base.
func addUsersToProjectParams(projectID string, target model.AddUsersToProjectTargetInput) (bulk.BulkAddUsersToProjectParams, error) {
	params := bulk.BulkAddUsersToProjectParams{ProjectID: projectID}
	hasAge := target.MinAge != nil || target.MaxAge != nil

	if target.All != nil && *target.All {
		if hasAge {
			return params, fmt.Errorf("choose either all users or an age range, not both")
		}
		return params, nil
	}
	if !hasAge {
		return params, fmt.Errorf("choose all users or an age range")
	}

	for _, age := range []*int{target.MinAge, target.MaxAge} {
		if age != nil && (*age < 0 || *age > maxTargetAge) {
			return params, fmt.Errorf("age must be between 0 and %d", maxTargetAge)
		}
	}
	if target.MinAge != nil && target.MaxAge != nil && *target.MinAge > *target.MaxAge {
		return params, fmt.Errorf("minimum age cannot be higher than maximum age")
	}

	if target.MinAge != nil {
		minAge := int32(*target.MinAge)
		params.MinAge = &minAge
	}
	if target.MaxAge != nil {
		maxAge := int32(*target.MaxAge)
		params.MaxAge = &maxAge
	}
	return params, nil
}
