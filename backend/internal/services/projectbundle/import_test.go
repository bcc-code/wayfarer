package projectbundle_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"testing"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	pb "github.com/bcc-media/wayfarer/internal/services/projectbundle"
	"github.com/bcc-media/wayfarer/internal/services/projectbundle/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	projectID = "PR01ARZ3NDEKTSV4RRFFQ69G5FAV"
	adminID   = "US01ARZ3NDEKTSV4RRFFQ69G5FAV"
)

func testPNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))))
	return buf.Bytes()
}

func importBundle(t *testing.T) *pb.Bundle {
	t.Helper()
	img := testPNG(t)
	return &pb.Bundle{
		Manifest: pb.Manifest{
			FormatVersion: pb.FormatVersion,
			SchemaVersion: 123,
			ProjectID:     projectID,
			ProjectName:   "Camp",
			Churches:      map[string]int32{"CH_SOURCE": 77},
			Images: []pb.ImageEntry{
				{URL: "https://old.example/logo.png", File: "images/h1.png", Filename: "logo.png"},
				{URL: "https://cdn.old.example/logo.png", File: "images/h1.png", Filename: "logo.png"},
			},
		},
		Data: map[string][]pb.Row{
			pb.TableExternalContent: {
				{"id": "EC_BUNDLE_REUSED", "plan_id": "plan", "task_id": "t1"},
				{"id": "EC_BUNDLE_NEW", "plan_id": "plan", "task_id": "t2"},
			},
			pb.TableExternalContentTranslations: {
				{"external_content_id": "EC_BUNDLE_REUSED", "language_code": "en"},
				{"external_content_id": "EC_BUNDLE_NEW", "language_code": "en"},
			},
			pb.TableProjects: {{"id": projectID, "name": "Camp", "logo_url": "https://old.example/logo.png", "rules": "![x](https://cdn.old.example/logo.png)"}},
			pb.TableContentAchievementItems: {
				{"id": "CI1", "achievement_id": "AC1", "external_content_id": "EC_BUNDLE_REUSED"},
				{"id": "CI2", "achievement_id": "AC1", "external_content_id": "EC_BUNDLE_NEW"},
			},
			pb.TableWebhooks:           {{"id": "WH1", "project_id": projectID, "secret": "s3cret", "active": true}},
			pb.TableLeaderboardConfigs: {{"id": "LC1", "project_id": projectID, "name": "Mine", "filter": map[string]any{"churchId": "CH_SOURCE"}}},
			pb.TableConsents:           {{"id": "CN1", "project_id": projectID, "key": "photo", "version": json.Number("2")}},
			pb.TableChallenges:         {{"id": "CL1", "project_id": projectID, "plugin_challenge_id": "rename"}},
		},
		Files: map[string][]byte{"images/h1.png": img},
	}
}

// expectHappyTx wires a TxStore that accepts everything.
func expectHappyTx(tx *mocks.MockTxStore, b *pb.Bundle) {
	tx.EXPECT().ProjectExists(mock.Anything, projectID).Return(true, nil)
	tx.EXPECT().WipeProject(mock.Anything, projectID).Return(nil)
	tx.EXPECT().ExternalContentIDByPlanTask(mock.Anything, "plan", "t1").Return("EC_TARGET", true, nil)
	tx.EXPECT().ExternalContentIDByPlanTask(mock.Anything, "plan", "t2").Return("", false, nil)
	tx.EXPECT().ChurchIDsByExternalIDs(mock.Anything, []int32{77}).Return(map[int32]string{77: "CH_TARGET"}, nil)
	tx.EXPECT().ExistingIDs(mock.Anything, mock.Anything, mock.Anything).Return(nil, nil)
	tx.EXPECT().ConsentKeyVersionExists(mock.Anything, "photo", int32(2)).Return(false, nil)
	tx.EXPECT().PluginChallengeIDExists(mock.Anything, "rename").Return(false, nil)
	tx.EXPECT().InsertRows(mock.Anything, mock.Anything, mock.Anything).Return(nil)
	tx.EXPECT().CountScoped(mock.Anything, mock.Anything, projectID).RunAndReturn(
		func(_ context.Context, t pb.Table, _ string) (int, error) { return len(b.Data[t.Name]), nil })
}

func TestImport_RefusesProduction(t *testing.T) {
	store := mocks.NewMockStore(t) // no calls expected
	im := pb.NewImporter(store, nil, "production")
	_, err := im.Import(context.Background(), importBundle(t), pb.ImportOptions{UserID: adminID})
	assert.ErrorIs(t, err, pb.ErrProductionRefused)
}

func TestImport_SchemaMismatch(t *testing.T) {
	store := mocks.NewMockStore(t)
	store.EXPECT().SchemaVersion(mock.Anything).Return(124, nil)
	im := pb.NewImporter(store, nil, "development")
	_, err := im.Import(context.Background(), importBundle(t), pb.ImportOptions{UserID: adminID})
	assert.ErrorIs(t, err, pb.ErrSchemaMismatch)
}

func TestImport_InvalidBundle(t *testing.T) {
	store := mocks.NewMockStore(t)
	b := importBundle(t)
	b.Data["users"] = []pb.Row{{"id": "US1"}}
	_, err := pb.NewImporter(store, nil, "development").Import(context.Background(), b, pb.ImportOptions{})
	assert.ErrorIs(t, err, pb.ErrInvalidBundle)
}

func TestImport_ReplacesProject(t *testing.T) {
	b := importBundle(t)
	store := mocks.NewMockStore(t)
	tx := mocks.NewMockTxStore(t)
	files := mocks.NewMockFileStore(t)

	store.EXPECT().SchemaVersion(mock.Anything).Return(123, nil)
	// Both URLs share one file: it is stored once.
	files.EXPECT().StoreFile(mock.Anything, b.Files["images/h1.png"], "logo.png", adminID).
		Return(&sqlc.FileUpload{PublicUrl: "https://new.example/FL1.png"}, nil).Once()
	store.EXPECT().InTx(mock.Anything, true, mock.Anything).RunAndReturn(
		func(_ context.Context, _ bool, fn func(pb.TxStore) error) error { return fn(tx) })
	expectHappyTx(tx, b)

	res, err := pb.NewImporter(store, files, "development").Import(context.Background(), b, pb.ImportOptions{UserID: adminID})
	require.NoError(t, err)

	assert.True(t, res.ReplacedProject)
	assert.Equal(t, 2, res.Images)
	assert.Equal(t, 1, res.ReusedContent)

	project := b.Data[pb.TableProjects][0]
	assert.Equal(t, "https://new.example/FL1.png", project["logo_url"])
	assert.Equal(t, "![x](https://new.example/FL1.png)", project["rules"])

	webhook := b.Data[pb.TableWebhooks][0]
	assert.Nil(t, webhook["secret"])
	assert.Equal(t, false, webhook["active"])

	assert.Equal(t, map[string]any{"churchId": "CH_TARGET"}, b.Data[pb.TableLeaderboardConfigs][0]["filter"])

	// The reused external content is not inserted; items point at the target row.
	assert.Equal(t, []string{"EC_BUNDLE_NEW"}, pb.StringColumn(b.Data[pb.TableExternalContent], "id"))
	assert.Equal(t, []string{"EC_BUNDLE_NEW"}, pb.StringColumn(b.Data[pb.TableExternalContentTranslations], "external_content_id"))
	assert.Equal(t, []string{"EC_TARGET", "EC_BUNDLE_NEW"}, pb.StringColumn(b.Data[pb.TableContentAchievementItems], "external_content_id"))
}

func TestImport_DryRunRollsBackAndSkipsImages(t *testing.T) {
	b := importBundle(t)
	store := mocks.NewMockStore(t)
	tx := mocks.NewMockTxStore(t)
	files := mocks.NewMockFileStore(t) // no StoreFile expected

	store.EXPECT().SchemaVersion(mock.Anything).Return(123, nil)
	store.EXPECT().InTx(mock.Anything, false, mock.Anything).RunAndReturn(
		func(_ context.Context, _ bool, fn func(pb.TxStore) error) error { return fn(tx) })
	expectHappyTx(tx, b)

	res, err := pb.NewImporter(store, files, "development").Import(context.Background(), b, pb.ImportOptions{UserID: adminID, DryRun: true})
	require.NoError(t, err)
	assert.True(t, res.DryRun)
	assert.Equal(t, "https://old.example/logo.png", b.Data[pb.TableProjects][0]["logo_url"])
}

func TestImport_NoObjectStorageKeepsURLs(t *testing.T) {
	b := importBundle(t)
	store := mocks.NewMockStore(t)
	tx := mocks.NewMockTxStore(t)
	store.EXPECT().SchemaVersion(mock.Anything).Return(123, nil)
	store.EXPECT().InTx(mock.Anything, true, mock.Anything).RunAndReturn(
		func(_ context.Context, _ bool, fn func(pb.TxStore) error) error { return fn(tx) })
	expectHappyTx(tx, b)

	res, err := pb.NewImporter(store, nil, "development").Import(context.Background(), b, pb.ImportOptions{UserID: adminID})
	require.NoError(t, err)
	assert.Equal(t, "https://old.example/logo.png", b.Data[pb.TableProjects][0]["logo_url"])
	assert.Contains(t, res.Warnings, "object storage is not configured: images keep their original URLs")
}

func TestImport_ConflictAborts(t *testing.T) {
	b := importBundle(t)
	store := mocks.NewMockStore(t)
	tx := mocks.NewMockTxStore(t)
	store.EXPECT().SchemaVersion(mock.Anything).Return(123, nil)
	store.EXPECT().InTx(mock.Anything, false, mock.Anything).RunAndReturn(
		func(_ context.Context, _ bool, fn func(pb.TxStore) error) error { return fn(tx) })

	tx.EXPECT().ProjectExists(mock.Anything, projectID).Return(false, nil)
	tx.EXPECT().ExternalContentIDByPlanTask(mock.Anything, "plan", mock.Anything).Return("", false, nil)
	tx.EXPECT().ChurchIDsByExternalIDs(mock.Anything, mock.Anything).Return(map[int32]string{}, nil)
	tx.EXPECT().ExistingIDs(mock.Anything, mock.MatchedBy(func(t pb.Table) bool { return t.Name == pb.TableChallenges }), mock.Anything).
		Return([]string{"CL1"}, nil)
	tx.EXPECT().ExistingIDs(mock.Anything, mock.Anything, mock.Anything).Return(nil, nil)
	tx.EXPECT().ConsentKeyVersionExists(mock.Anything, "photo", int32(2)).Return(true, nil)
	tx.EXPECT().PluginChallengeIDExists(mock.Anything, "rename").Return(false, nil)
	// No InsertRows: the conflict stops the import first.

	_, err := pb.NewImporter(store, nil, "development").Import(context.Background(), b, pb.ImportOptions{UserID: adminID, DryRun: true})
	require.ErrorIs(t, err, pb.ErrConflict)
	assert.Contains(t, err.Error(), "challenges ids already used elsewhere: CL1")
	assert.Contains(t, err.Error(), `consent "photo" version 2`)
}

func TestImport_ScopeCountMismatchAborts(t *testing.T) {
	b := importBundle(t)
	store := mocks.NewMockStore(t)
	tx := mocks.NewMockTxStore(t)
	store.EXPECT().SchemaVersion(mock.Anything).Return(123, nil)
	store.EXPECT().InTx(mock.Anything, false, mock.Anything).RunAndReturn(
		func(_ context.Context, _ bool, fn func(pb.TxStore) error) error { return fn(tx) })

	tx.EXPECT().ProjectExists(mock.Anything, projectID).Return(false, nil)
	tx.EXPECT().ExternalContentIDByPlanTask(mock.Anything, "plan", mock.Anything).Return("", false, nil)
	tx.EXPECT().ChurchIDsByExternalIDs(mock.Anything, mock.Anything).Return(map[int32]string{}, nil)
	tx.EXPECT().ExistingIDs(mock.Anything, mock.Anything, mock.Anything).Return(nil, nil)
	tx.EXPECT().ConsentKeyVersionExists(mock.Anything, mock.Anything, mock.Anything).Return(false, nil)
	tx.EXPECT().PluginChallengeIDExists(mock.Anything, mock.Anything).Return(false, nil)
	tx.EXPECT().InsertRows(mock.Anything, mock.Anything, mock.Anything).Return(nil)
	tx.EXPECT().CountScoped(mock.Anything, mock.Anything, projectID).Return(0, nil)

	_, err := pb.NewImporter(store, nil, "development").Import(context.Background(), b, pb.ImportOptions{DryRun: true})
	assert.ErrorIs(t, err, pb.ErrInvalidBundle)
}

func TestImport_ImageStoreFailureAborts(t *testing.T) {
	b := importBundle(t)
	store := mocks.NewMockStore(t)
	files := mocks.NewMockFileStore(t)
	store.EXPECT().SchemaVersion(mock.Anything).Return(123, nil)
	files.EXPECT().StoreFile(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil, errors.New("s3 down"))

	_, err := pb.NewImporter(store, files, "development").Import(context.Background(), b, pb.ImportOptions{UserID: adminID})
	assert.ErrorContains(t, err, "s3 down")
}
