package projectbundle

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRewriteURLs(t *testing.T) {
	rows := []Row{
		{
			"image_url":   "https://cdn.example/a.png",
			"description": `<p><img src="https://cdn.example/a.png"> and <img src="https://cdn.example/a.png.webp"></p>`,
			"plugin_data": map[string]any{"nested": []any{"https://cdn.example/b.jpg", 3}},
			"points":      7,
			"untouched":   "https://elsewhere.example/x.png",
		},
	}
	RewriteURLs(rows, map[string]string{
		"https://cdn.example/a.png":      "https://new.example/A.png",
		"https://cdn.example/a.png.webp": "https://new.example/A.webp",
		"https://cdn.example/b.jpg":      "https://new.example/B.jpg",
	})

	row := rows[0]
	assert.Equal(t, "https://new.example/A.png", row["image_url"])
	assert.Equal(t, `<p><img src="https://new.example/A.png"> and <img src="https://new.example/A.webp"></p>`, row["description"],
		"the longer URL must win over its prefix")
	assert.Equal(t, []any{"https://new.example/B.jpg", 3}, row["plugin_data"].(map[string]any)["nested"])
	assert.Equal(t, 7, row["points"])
	assert.Equal(t, "https://elsewhere.example/x.png", row["untouched"])
}

func TestRewriteURLs_EmptyMappingIsNoop(t *testing.T) {
	rows := []Row{{"a": "https://x"}}
	RewriteURLs(rows, nil)
	assert.Equal(t, "https://x", rows[0]["a"])
}

func TestURLsInText(t *testing.T) {
	rows := []Row{
		{"d": `see ![img](https://cdn.example/m.png) and <a href='https://site.example/page'>x</a>`},
		{"d": "https://cdn.example/m.png", "n": nil, "j": map[string]any{"k": "http://plain.example/p.gif more"}},
	}
	assert.Equal(t, []string{
		"http://plain.example/p.gif",
		"https://cdn.example/m.png",
		"https://site.example/page",
	}, URLsInText(rows))
}

func TestImageColumnURLs(t *testing.T) {
	tbl := Table{ImageColumns: []string{"image_pending", "image_completed"}}
	rows := []Row{
		{"image_pending": "https://cdn.example/p.png", "image_completed": ""},
		{"image_pending": nil, "image_completed": "/relative.png"},
		{"image_pending": "http://cdn.example/q.png", "other": "https://ignored"},
	}
	assert.Equal(t, []string{"https://cdn.example/p.png", "http://cdn.example/q.png"}, ImageColumnURLs(tbl, rows))
}

func TestRemapLeaderboardFilters(t *testing.T) {
	rows := []Row{
		{"name": "Church board", "filter": map[string]any{"churchId": "CH_SOURCE_A", "gender": "MALE"}},
		{"name": "Unknown church", "filter": map[string]any{"churchId": "CH_SOURCE_B"}},
		{"name": "Team board", "filter": map[string]any{"teamId": "TM1", "superTeamId": "ST1", "minScore": 3}},
		{"name": "No filter", "filter": nil},
	}
	warnings := RemapLeaderboardFilters(rows,
		map[string]int32{"CH_SOURCE_A": 10, "CH_SOURCE_B": 20},
		map[int32]string{10: "CH_TARGET_A"},
	)

	assert.Equal(t, map[string]any{"churchId": "CH_TARGET_A", "gender": "MALE"}, rows[0]["filter"])
	assert.Equal(t, map[string]any{}, rows[1]["filter"])
	assert.Equal(t, map[string]any{"minScore": 3}, rows[2]["filter"])
	assert.Nil(t, rows[3]["filter"])
	assert.Len(t, warnings, 3)
	assert.Contains(t, warnings[2], "Unknown church")
}

func TestStripTeamFilters(t *testing.T) {
	rows := []Row{
		{"name": "Team board", "filter": map[string]any{"teamId": "TM1", "superTeamId": "ST1", "gender": "MALE"}},
		{"name": "Plain", "filter": map[string]any{"churchId": "CH1"}},
		{"name": "None", "filter": nil},
	}
	warnings := StripTeamFilters(rows)
	assert.Equal(t, map[string]any{"gender": "MALE"}, rows[0]["filter"])
	assert.Equal(t, map[string]any{"churchId": "CH1"}, rows[1]["filter"])
	assert.Len(t, warnings, 2)
}

func TestPluginDataWarnings(t *testing.T) {
	warnings := PluginDataWarnings([]Row{
		{"name": "Rename team", "plugin_data": map[string]any{"x": 1}},
		{"name": "Simple", "plugin_data": nil},
		{"name": "No column"},
	})
	assert.Len(t, warnings, 1)
	assert.Contains(t, warnings[0], "Rename team")
}

func TestIsProduction(t *testing.T) {
	for _, env := range []string{"production", "Production", " PRODUCTION ", "prod"} {
		assert.True(t, IsProduction(env), env)
	}
	for _, env := range []string{"", "development", "staging", "e2e"} {
		assert.False(t, IsProduction(env), env)
	}
}

func TestFilterChurchIDs(t *testing.T) {
	rows := []Row{
		{"filter": map[string]any{"churchId": "CH1"}},
		{"filter": map[string]any{"churchId": ""}},
		{"filter": nil},
	}
	assert.Equal(t, []string{"CH1"}, FilterChurchIDs(rows))
}

func TestRemapColumnAndStringColumn(t *testing.T) {
	rows := []Row{{"c": "a"}, {"c": "b"}, {"c": nil}}
	RemapColumn(rows, "c", map[string]string{"a": "z"})
	assert.Equal(t, []string{"z", "b"}, StringColumn(rows, "c"))
}
