package projectbundle

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// urlPattern finds http(s) URLs inside free text such as HTML or markdown.
// It stops at whitespace, quotes, angle brackets and parentheses, which
// covers src="...", markdown ![](...) and bare URLs.
var urlPattern = regexp.MustCompile(`https?://[^\s"'<>()\\]+`)

// walkStrings calls fn for every string inside v, recursing into maps and
// slices, and replaces each with fn's result.
func walkStrings(v any, fn func(string) string) any {
	switch x := v.(type) {
	case string:
		return fn(x)
	case map[string]any:
		for k, e := range x {
			x[k] = walkStrings(e, fn)
		}
		return x
	case Row:
		for k, e := range x {
			x[k] = walkStrings(e, fn)
		}
		return x
	case []any:
		for i, e := range x {
			x[i] = walkStrings(e, fn)
		}
		return x
	default:
		return v
	}
}

// URLsInText returns every URL found in the strings of rows.
func URLsInText(rows []Row) []string {
	seen := map[string]bool{}
	var out []string
	for _, row := range rows {
		walkStrings(row, func(s string) string {
			for _, u := range urlPattern.FindAllString(s, -1) {
				if !seen[u] {
					seen[u] = true
					out = append(out, u)
				}
			}
			return s
		})
	}
	sort.Strings(out)
	return out
}

// ImageColumnURLs returns the http(s) URLs held in the table's image columns.
func ImageColumnURLs(t Table, rows []Row) []string {
	var out []string
	for _, row := range rows {
		for _, col := range t.ImageColumns {
			if s, ok := row[col].(string); ok && isHTTPURL(s) {
				out = append(out, s)
			}
		}
	}
	return out
}

func isHTTPURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// RewriteURLs replaces every occurrence of each old URL with its new URL in
// every string of rows, including inside HTML and nested JSON. Longer URLs are
// matched first so a URL that is a prefix of another does not break it.
func RewriteURLs(rows []Row, mapping map[string]string) {
	if len(mapping) == 0 {
		return
	}
	olds := make([]string, 0, len(mapping))
	for old := range mapping {
		olds = append(olds, old)
	}
	sort.Slice(olds, func(i, j int) bool {
		if len(olds[i]) != len(olds[j]) {
			return len(olds[i]) > len(olds[j])
		}
		return olds[i] < olds[j]
	})
	pairs := make([]string, 0, 2*len(olds))
	for _, old := range olds {
		pairs = append(pairs, old, mapping[old])
	}
	r := strings.NewReplacer(pairs...)
	for _, row := range rows {
		walkStrings(row, r.Replace)
	}
}

// FilterChurchIDs returns the churchId values used by leaderboard config
// filters.
func FilterChurchIDs(rows []Row) []string {
	var out []string
	for _, row := range rows {
		f, _ := row["filter"].(map[string]any)
		if id, ok := f["churchId"].(string); ok && id != "" {
			out = append(out, id)
		}
	}
	return out
}

// StripTeamFilters removes teamId and superTeamId from leaderboard config
// filters: teams and super teams are not part of the bundle, so the ids would
// point at nothing on the target. Each removal is reported as a warning.
func StripTeamFilters(rows []Row) []string {
	var warnings []string
	for _, row := range rows {
		f, ok := row["filter"].(map[string]any)
		if !ok {
			continue
		}
		name, _ := row["name"].(string)
		for _, key := range []string{"teamId", "superTeamId"} {
			if v, ok := f[key]; ok && v != nil {
				delete(f, key)
				warnings = append(warnings, fmt.Sprintf("leaderboard %q: removed %s filter (teams are not exported)", name, key))
			}
		}
	}
	return warnings
}

// PluginDataWarnings reports challenges whose plugin_data is exported as-is.
// It is free-form JSON owned by the plugin, so nothing in it is filtered.
func PluginDataWarnings(rows []Row) []string {
	var warnings []string
	for _, row := range rows {
		if v, ok := row["plugin_data"]; ok && v != nil {
			name, _ := row["name"].(string)
			warnings = append(warnings, fmt.Sprintf("challenge %q: plugin_data is exported as-is; check it holds no personal data before sharing the file", name))
		}
	}
	return warnings
}

// RemapLeaderboardFilters rewrites leaderboard config filters for the target
// instance. churchId is translated through the source's church external ids
// (sourceChurches: source church id → external id) to the target's church
// (targetChurches: external id → target church id). teamId and superTeamId
// are dropped (see StripTeamFilters). Every change is reported as a warning.
func RemapLeaderboardFilters(rows []Row, sourceChurches map[string]int32, targetChurches map[int32]string) []string {
	// Bundles from this exporter have no team filters; older or hand-made
	// ones might.
	warnings := StripTeamFilters(rows)
	for _, row := range rows {
		f, ok := row["filter"].(map[string]any)
		if !ok {
			continue
		}
		name, _ := row["name"].(string)
		id, ok := f["churchId"].(string)
		if !ok || id == "" {
			continue
		}
		ext, known := sourceChurches[id]
		target, found := targetChurches[ext]
		if known && found {
			f["churchId"] = target
			continue
		}
		delete(f, "churchId")
		warnings = append(warnings, fmt.Sprintf("leaderboard %q: removed churchId filter (church not found on this instance)", name))
	}
	return warnings
}

// RemapColumn replaces values of col found in mapping.
func RemapColumn(rows []Row, col string, mapping map[string]string) {
	for _, row := range rows {
		if v, ok := row[col].(string); ok {
			if n, ok := mapping[v]; ok {
				row[col] = n
			}
		}
	}
}

// StringColumn returns the string values of col.
func StringColumn(rows []Row, col string) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		if v, ok := row[col].(string); ok {
			out = append(out, v)
		}
	}
	return out
}

// intValue reads an integer column decoded with UseNumber or as float64.
func intValue(v any) (int64, bool) {
	switch x := v.(type) {
	case json.Number:
		n, err := x.Int64()
		return n, err == nil
	case float64:
		return int64(x), true
	case int64:
		return x, true
	case int:
		return int64(x), true
	}
	return 0, false
}
