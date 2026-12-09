-- +goose Up
-- +goose StatementBegin

-- GDPR erasure (notes/gdpr-erasure.md). An erased user keeps a tombstone row
-- in `users` (same id, personal fields anonymized) so admin references such as
-- user_roles.assigned_by stay valid. scrubbed_at marks that row.
ALTER TABLE users ADD COLUMN scrubbed_at TIMESTAMPTZ;

-- One row per erasure: the audit trail, and the suppression list that keeps
-- the Members import from re-creating the person. members_id / person_uuid
-- are the identifiers the user row had (or the ones the superadmin looked up
-- when the person had no user row).
CREATE TABLE gdpr_erasures (
    id CHAR(28) PRIMARY KEY CHECK (id ~ '^GE[0-9A-Z]{26}$'),
    user_id CHAR(28) REFERENCES users(id) ON DELETE SET NULL,
    members_id VARCHAR(255),
    person_uuid UUID,
    erased_by CHAR(28) REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_gdpr_erasures_members_id ON gdpr_erasures(members_id) WHERE members_id IS NOT NULL;
CREATE INDEX idx_gdpr_erasures_person_uuid ON gdpr_erasures(person_uuid) WHERE person_uuid IS NOT NULL;
CREATE INDEX idx_gdpr_erasures_user_id ON gdpr_erasures(user_id) WHERE user_id IS NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS gdpr_erasures;
ALTER TABLE users DROP COLUMN IF EXISTS scrubbed_at;
-- +goose StatementEnd
