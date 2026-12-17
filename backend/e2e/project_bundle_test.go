package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"sort"
	"strings"
	"testing"

	"github.com/bcc-media/wayfarer/e2e/testutil"
	"github.com/bcc-media/wayfarer/internal/services/projectbundle"
	"github.com/bcc-media/wayfarer/internal/ulid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const bundleOldLogo = "https://cdn.source.example/logo.png"

// bundleFetcher serves a PNG for every URL.
type bundleFetcher struct{ png []byte }

func (f bundleFetcher) Fetch(context.Context, string) ([]byte, error) { return f.png, nil }

// roundTrip writes and re-reads a bundle: a fresh copy for every import, and
// the zip path exercised as the endpoints use it.
func roundTrip(t *testing.T, b *projectbundle.Bundle) *projectbundle.Bundle {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, b.Write(&buf))
	out, err := projectbundle.Read(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)
	return out
}

func canonical(t *testing.T, rows []projectbundle.Row) []string {
	t.Helper()
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		raw, err := json.Marshal(r)
		require.NoError(t, err)
		out = append(out, string(raw))
	}
	sort.Strings(out)
	return out
}

func bundleCount(t *testing.T, dbMgr *testutil.TestDBManager, query string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, dbMgr.DB.Pool.QueryRow(context.Background(), query, args...).Scan(&n))
	return n
}

// addBundleContent gives project p content the seed does not create (a quiz
// with a map pin question, translations, a project consent, a webhook, a
// leaderboard config, a content achievement) and runtime data about it.
func addBundleContent(t *testing.T, dbMgr *testutil.TestDBManager, p string, users []string, churchID string) {
	t.Helper()
	ctx := context.Background()
	exec := func(q string, args ...any) {
		t.Helper()
		_, err := dbMgr.DB.Pool.Exec(ctx, q, args...)
		require.NoError(t, err, q)
	}

	exec(`UPDATE projects SET logo_url = $2, rules = $3 WHERE id = $1`, p, bundleOldLogo,
		`Read this <img src="`+bundleOldLogo+`">`)
	exec(`INSERT INTO file_uploads (id, filename, stored_filename, file_size, mime_type, public_url, uploaded_by, width, height, blurhash)
		VALUES ($1, 'logo.png', 'logo.png', 68, 'image/png', $2, $3, 2, 2, 'LKO2?U%2Tw=w]~RBVZRi};RPxuwH')`,
		ulid.NewFileUploadID(), bundleOldLogo, users[0])
	exec(`INSERT INTO project_translations (project_id, language_code, name) VALUES ($1, 'en', 'Camp EN')`, p)
	linkID := ulid.NewExternalLinkID()
	exec(`INSERT INTO external_links (id, project_id, title, description, url, image_url, sort_order)
		VALUES ($1, $2, 'Companion', 'Read along', 'https://companion.example/read/1/', $3, 0)`, linkID, p, bundleOldLogo)
	exec(`INSERT INTO external_link_translations (external_link_id, language_code, title) VALUES ($1, 'en', 'Companion EN')`, linkID)

	challengeID, quizID := ulid.NewChallengeID(), ulid.NewQuizID()
	exec(`INSERT INTO challenges (id, project_id, name, description, button_text, challenge_type, plugin_data)
		VALUES ($1, $2, 'Quiz challenge', 'desc', 'Go', 'QUIZ', '{"nested": {"a": [1, 2.5]}}')`, challengeID, p)
	exec(`INSERT INTO quizzes (id, project_id, challenge_id, name, description, image_url) VALUES ($1, $2, $3, 'Quiz', 'd', $4)`,
		quizID, p, challengeID, bundleOldLogo)
	exec(`INSERT INTO quiz_translations (quiz_id, language_code, name) VALUES ($1, 'en', 'Quiz EN')`, quizID)

	q1, q2 := ulid.NewQuizQuestionID(), ulid.NewQuizQuestionID()
	exec(`INSERT INTO quiz_questions (id, quiz_id, question_type, question_text, question_order, min_value, betting_enabled,
		betting_multiplier_correct, betting_multiplier_wrong)
		VALUES ($1, $2, 'PREDEFINED', 'Which?', 1, 1.25, true, 2.5, 0.5)`, q1, quizID)
	exec(`INSERT INTO quiz_questions (id, quiz_id, question_type, question_text, question_order, points,
		map_scoring_mode, map_width, map_height, map_polygon, map_image_url)
		VALUES ($1, $2, 'MAP_PIN', 'Where?', 2, 10, 'POLYGON', 100, 50,
		ARRAY[point(1,1), point(50,1), point(25,40)], $3)`, q2, quizID, bundleOldLogo)
	exec(`INSERT INTO quiz_question_translations (question_id, language_code, question_text) VALUES ($1, 'en', 'Which EN')`, q1)
	a1 := ulid.NewQuizAnswerID()
	exec(`INSERT INTO quiz_predefined_answers (id, question_id, answer_text, is_correct, answer_order) VALUES ($1, $2, 'A', true, 1)`, a1, q1)
	exec(`INSERT INTO quiz_answer_translations (answer_id, language_code, answer_text) VALUES ($1, 'en', 'A EN')`, a1)

	consentID := ulid.NewConsentID()
	exec(`INSERT INTO consents (id, key, version, title, body, project_id) VALUES ($1, 'bundle-photo', 1, 'Photo', 'Body', $2)`, consentID, p)
	exec(`INSERT INTO consent_translations (consent_id, language_code, title) VALUES ($1, 'en', 'Photo EN')`, consentID)
	exec(`INSERT INTO webhooks (id, project_id, name, url, event_type, secret, active)
		VALUES ($1, $2, 'Hook', 'https://hooks.example/x', 'points_awarded', 'very-secret', true)`, ulid.NewWebhookID(), p)
	exec(`INSERT INTO leaderboard_configs (id, project_id, name, entity_type, filter)
		VALUES ($1, $2, 'My church', 'PERSONS', jsonb_build_object('churchId', $3::text, 'gender', 'FEMALE'))`,
		ulid.NewLeaderboardConfigID(), p, churchID)

	ecID := ulid.NewExternalContentID()
	require.NoError(t, dbMgr.CreateExternalContent(ctx, ecID, "bundle-plan", "task-1", "song", "ssf"))
	exec(`INSERT INTO external_content_translations (external_content_id, language_code, title) VALUES ($1, 'en', 'Song')`, ecID)
	require.NoError(t, dbMgr.CreateContentAchievement(ctx, ulid.NewAchievementID(), p, "Listen", 5, []string{ecID}, false))

	// Runtime data, which the import must remove.
	sessionID := ulid.NewQuizSessionID()
	exec(`INSERT INTO quiz_sessions (id, quiz_id, created_by) VALUES ($1, $2, $3)`, sessionID, quizID, users[0])
	exec(`INSERT INTO quiz_submissions (id, quiz_id, user_id, session_id, question_order) VALUES ($1, $2, $3, $4, '[]')`,
		ulid.NewQuizSubmissionID(), quizID, users[1], sessionID)
	exec(`INSERT INTO user_consent_history (id, user_id, consent_id, action, consent_key, occurred_at) VALUES ($1, $2, $3, 'ACCEPTED', 'bundle-photo', now())`,
		ulid.NewUserConsentHistoryID(), users[1], consentID)
	exec(`INSERT INTO bulk_jobs (id, operation_type, created_by, project_id, input_params) VALUES ($1, 'TEST', $2, $3, '{}')`,
		ulid.NewBulkJobID(), users[0], p)
	exec(`INSERT INTO leaderboard_apply_queue (user_id, project_id, points_delta) VALUES ($1, $2, 3)`, users[1], p)
}

func TestProjectBundle(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()
	require.NoError(t, dbMgr.Clean(ctx))
	data, err := dbMgr.Seed(ctx, 42, testutil.DefaultSeedConfig())
	require.NoError(t, err)

	projectA, projectB := data.ProjectIDs[0], data.ProjectIDs[1]
	addBundleContent(t, dbMgr, projectA, data.UserIDs, data.ChurchIDs[0])
	_, err = dbMgr.DB.Pool.Exec(ctx, `UPDATE churches SET external_id = 4242 WHERE id = $1`, data.ChurchIDs[0])
	require.NoError(t, err)

	var pngBuf bytes.Buffer
	require.NoError(t, png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 2, 2))))

	store := projectbundle.NewPgStore(dbMgr.DB.Pool, dbMgr.DB.Queries)
	exporter := projectbundle.NewExporter(store, bundleFetcher{png: pngBuf.Bytes()})

	bundle, err := exporter.Export(ctx, projectA, projectbundle.ExportOptions{})
	require.NoError(t, err)
	require.NoError(t, bundle.Validate())
	assert.Nil(t, bundle.Data[projectbundle.TableWebhooks][0]["secret"])
	assert.Equal(t, map[string]int32{data.ChurchIDs[0]: 4242}, bundle.Manifest.Churches)
	assert.NotEmpty(t, bundle.Data["achievements"])
	assert.Len(t, bundle.Data["quiz_questions"], 2)
	assert.Len(t, bundle.Data["external_links"], 1)
	assert.Len(t, bundle.Data["external_link_translations"], 1)
	assert.NotEmpty(t, bundle.Data[projectbundle.TableExternalContent])
	require.Len(t, bundle.Manifest.Images, 1, "the uploaded logo, used in five places")
	assert.Equal(t, bundleOldLogo, bundle.Manifest.Images[0].URL)
	assert.Empty(t, bundle.Files)

	scoreB := bundleCount(t, dbMgr, `SELECT count(*) FROM score_journal WHERE project_id = $1`, projectB)
	require.Positive(t, bundleCount(t, dbMgr, `SELECT count(*) FROM score_journal WHERE project_id = $1`, projectA),
		"the seed must give the project runtime data to wipe")

	t.Run("refused in production", func(t *testing.T) {
		_, err := projectbundle.NewImporter(store, "production").Import(ctx, roundTrip(t, bundle), projectbundle.ImportOptions{UserID: data.UserIDs[0]})
		assert.ErrorIs(t, err, projectbundle.ErrProductionRefused)
	})

	t.Run("dry run changes nothing", func(t *testing.T) {
		before := bundleCount(t, dbMgr, `SELECT count(*) FROM score_journal WHERE project_id = $1`, projectA)
		res, err := projectbundle.NewImporter(store, "development").
			Import(ctx, roundTrip(t, bundle), projectbundle.ImportOptions{UserID: data.UserIDs[0], DryRun: true})
		require.NoError(t, err)
		assert.True(t, res.ReplacedProject)
		assert.Equal(t, before, bundleCount(t, dbMgr, `SELECT count(*) FROM score_journal WHERE project_id = $1`, projectA))
		assert.Equal(t, 1, bundleCount(t, dbMgr, `SELECT count(*) FROM bulk_jobs WHERE project_id = $1`, projectA))
	})

	t.Run("replaces the project", func(t *testing.T) {
		// As on another instance: the image's upload row is not there yet.
		_, err := dbMgr.DB.Pool.Exec(ctx, `DELETE FROM file_uploads WHERE public_url = $1`, bundleOldLogo)
		require.NoError(t, err)

		res, err := projectbundle.NewImporter(store, "development").
			Import(ctx, roundTrip(t, bundle), projectbundle.ImportOptions{UserID: data.UserIDs[0]})
		require.NoError(t, err)
		assert.True(t, res.ReplacedProject)
		assert.Equal(t, len(bundle.Data[projectbundle.TableExternalContent]), res.ReusedContent, "the external content already exists on this instance")
		assert.Equal(t, 1, res.Images, "the image URL is registered")
		assert.Equal(t, 1, bundleCount(t, dbMgr,
			`SELECT count(*) FROM file_uploads WHERE public_url = $1 AND blurhash IS NOT NULL AND width = 2 AND uploaded_by = $2`,
			bundleOldLogo, data.UserIDs[0]))

		// Runtime data is gone.
		for _, q := range []string{
			`SELECT count(*) FROM score_journal WHERE project_id = $1`,
			`SELECT count(*) FROM leaderboard_project_persons WHERE project_id = $1`,
			`SELECT count(*) FROM user_projects WHERE project_id = $1`,
			`SELECT count(*) FROM teams WHERE project_id = $1`,
			`SELECT count(*) FROM bulk_jobs WHERE project_id = $1`,
			`SELECT count(*) FROM leaderboard_apply_queue WHERE project_id = $1`,
			`SELECT count(*) FROM quiz_sessions s JOIN quizzes q ON q.id = s.quiz_id WHERE q.project_id = $1`,
			`SELECT count(*) FROM user_consent_history h JOIN consents c ON c.id = h.consent_id WHERE c.project_id = $1`,
			`SELECT count(*) FROM user_achievements ua JOIN achievements a ON a.id = ua.achievement_id WHERE a.project_id = $1`,
		} {
			assert.Zero(t, bundleCount(t, dbMgr, q, projectA), q)
		}
		// The other project is untouched.
		assert.Equal(t, scoreB, bundleCount(t, dbMgr, `SELECT count(*) FROM score_journal WHERE project_id = $1`, projectB))

		// Content is identical apart from the deliberate changes.
		after, err := exporter.Export(ctx, projectA, projectbundle.ExportOptions{})
		require.NoError(t, err)
		expected := roundTrip(t, bundle)
		for _, tbl := range projectbundle.Tables {
			want := expected.Data[tbl.Name]
			got := after.Data[tbl.Name]
			switch tbl.Name {
			case projectbundle.TableWebhooks:
				require.Len(t, got, 1)
				assert.Equal(t, false, got[0]["active"])
				assert.Nil(t, got[0]["secret"])
				continue
			}
			assert.Equal(t, canonical(t, want), canonical(t, got), tbl.Name)
		}
		assert.Equal(t, bundle.Manifest.Images, after.Manifest.Images, "image metadata survives the round trip")
		polygon := after.Data["quiz_questions"]
		assert.Contains(t, canonical(t, polygon)[0]+canonical(t, polygon)[1], "(25,40)")
	})

	t.Run("creates the project on an empty instance", func(t *testing.T) {
		require.NoError(t, dbMgr.Clean(ctx))
		res, err := projectbundle.NewImporter(store, "development").
			Import(ctx, roundTrip(t, bundle), projectbundle.ImportOptions{UserID: ""})
		require.NoError(t, err)
		assert.False(t, res.ReplacedProject)
		assert.Zero(t, res.ReusedContent)
		assert.True(t, containsWarning(res.Warnings, "churchId"), res.Warnings)

		after, err := exporter.Export(ctx, projectA, projectbundle.ExportOptions{})
		require.NoError(t, err)
		assert.Equal(t, canonical(t, bundle.Data["quiz_questions"]), canonical(t, after.Data["quiz_questions"]))
		assert.Equal(t, canonical(t, bundle.Data[projectbundle.TableExternalContent]), canonical(t, after.Data[projectbundle.TableExternalContent]))
		assert.Equal(t, canonical(t, bundle.Data[projectbundle.TableExternalContentTranslations]), canonical(t, after.Data[projectbundle.TableExternalContentTranslations]))
		assert.Equal(t, bundleOldLogo, after.Data[projectbundle.TableProjects][0]["logo_url"], "image URLs are kept")
		filter := after.Data[projectbundle.TableLeaderboardConfigs][0]["filter"].(map[string]any)
		assert.Equal(t, map[string]any{"gender": "FEMALE"}, filter)
	})

	t.Run("export with images carries the files, import ignores them", func(t *testing.T) {
		withImages, err := exporter.Export(ctx, projectA, projectbundle.ExportOptions{IncludeImages: true})
		require.NoError(t, err)
		assert.True(t, withImages.Manifest.IncludesImages)
		assert.Len(t, withImages.Files, 1)

		read := roundTrip(t, withImages)
		assert.Empty(t, read.Files)
		_, err = projectbundle.NewImporter(store, "development").Import(ctx, read, projectbundle.ImportOptions{DryRun: true})
		require.NoError(t, err)
	})

	t.Run("refuses ids used by another project", func(t *testing.T) {
		clash := roundTrip(t, bundle)
		otherID := ulid.NewProjectID()
		clash.Manifest.ProjectID = otherID
		for _, rows := range clash.Data {
			for _, row := range rows {
				if _, ok := row["project_id"]; ok {
					row["project_id"] = otherID
				}
			}
		}
		clash.Data[projectbundle.TableProjects][0]["id"] = otherID

		_, err := projectbundle.NewImporter(store, "development").Import(ctx, clash, projectbundle.ImportOptions{})
		require.ErrorIs(t, err, projectbundle.ErrConflict)
		assert.Contains(t, err.Error(), "quizzes ids already used elsewhere")
		assert.Contains(t, err.Error(), `consent "bundle-photo" version 1`)
		assert.Zero(t, bundleCount(t, dbMgr, `SELECT count(*) FROM projects WHERE id = $1`, otherID))
	})

	t.Run("schema mismatch", func(t *testing.T) {
		old := roundTrip(t, bundle)
		old.Manifest.SchemaVersion--
		_, err := projectbundle.NewImporter(store, "development").Import(ctx, old, projectbundle.ImportOptions{})
		assert.ErrorIs(t, err, projectbundle.ErrSchemaMismatch)
	})
}

func containsWarning(warnings []string, part string) bool {
	for _, w := range warnings {
		if strings.Contains(w, part) {
			return true
		}
	}
	return false
}

// TestProjectBundleRegistryCoversSchema fails when a table is added without
// deciding whether project export includes it: every table in the database
// must be listed in projectbundle.Tables or projectbundle.RuntimeTables (or
// be one of the instance-wide tables below).
func TestProjectBundleRegistryCoversSchema(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()

	instanceWide := map[string]bool{"goose_db_version": true}
	known := map[string]bool{}
	for _, tbl := range projectbundle.Tables {
		known[tbl.Name] = true
	}
	for _, name := range projectbundle.RuntimeTables {
		known[name] = true
	}

	rows, err := dbMgr.DB.Pool.Query(ctx, `
		SELECT table_name FROM information_schema.tables
		WHERE table_schema = 'public' AND table_type = 'BASE TABLE' ORDER BY 1`)
	require.NoError(t, err)
	defer rows.Close()
	var missing []string
	existing := map[string]bool{}
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		existing[name] = true
		if !known[name] && !instanceWide[name] {
			missing = append(missing, name)
		}
	}
	require.NoError(t, rows.Err())
	assert.Empty(t, missing, "classify these tables in internal/services/projectbundle/tables.go")

	for name := range known {
		assert.True(t, existing[name], "registry lists %s, which does not exist", name)
	}
}
