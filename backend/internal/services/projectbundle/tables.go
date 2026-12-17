// Package projectbundle exports a project's authored content (no runtime or
// personal data) into a self-contained zip bundle with its images, and imports
// such a bundle on another instance, replacing the project wholesale.
//
// See notes/project-export-import.md.
package projectbundle

// Table describes one table copied by the bundle.
//
// Scope is a SQL predicate over the alias "t" selecting the table's rows that
// belong to the project, with the project id as $1. Table names and scopes
// only ever come from this registry, never from input.
type Table struct {
	Name  string
	Scope string
	// IDColumn is the single-column primary key, checked for collisions with
	// rows outside the project on import. Empty for composite keys, whose
	// parents are checked instead.
	IDColumn string
	// ImageColumns hold image URLs to bundle.
	ImageColumns []string
	// Global tables are shared between projects. They are never wiped; the
	// import reuses an existing matching row instead of inserting its own.
	Global bool
}

const (
	scopeEvents        = `SELECT id FROM events WHERE project_id = $1`
	scopeChallenges    = `SELECT id FROM challenges WHERE project_id = $1`
	scopeQuizzes       = `SELECT id FROM quizzes WHERE project_id = $1`
	scopeQuestions     = `SELECT qq.id FROM quiz_questions qq JOIN quizzes q ON q.id = qq.quiz_id WHERE q.project_id = $1`
	scopeAnswers       = `SELECT qa.id FROM quiz_predefined_answers qa JOIN quiz_questions qq ON qq.id = qa.question_id JOIN quizzes q ON q.id = qq.quiz_id WHERE q.project_id = $1`
	scopeAchievements  = `SELECT id FROM achievements WHERE project_id = $1`
	scopeConsents      = `SELECT id FROM consents WHERE project_id = $1`
	scopeExternalLinks = `SELECT id FROM external_links WHERE project_id = $1`
	scopeExternal      = `SELECT ci.external_content_id FROM content_achievement_items ci JOIN achievements a ON a.id = ci.achievement_id WHERE a.project_id = $1
		UNION SELECT si.external_content_id FROM streak_achievement_items si JOIN achievements a ON a.id = si.achievement_id WHERE a.project_id = $1`
)

// Table names that need special handling.
const (
	TableProjects                    = "projects"
	TableWebhooks                    = "webhooks"
	TableConsents                    = "consents"
	TableChallenges                  = "challenges"
	TableLeaderboardConfigs          = "leaderboard_configs"
	TableExternalContent             = "external_content"
	TableExternalContentTranslations = "external_content_translations"
	TableContentAchievementItems     = "content_achievement_items"
	TableStreakAchievementItems      = "streak_achievement_items"
)

// Tables is every table in the bundle, in insert order: parents before
// children. The global external content tables come first because the
// achievement items reference them.
var Tables = []Table{
	{Name: TableExternalContent, Scope: `t.id IN (` + scopeExternal + `)`, IDColumn: "id", Global: true},
	{Name: TableExternalContentTranslations, Scope: `t.external_content_id IN (` + scopeExternal + `)`, Global: true},

	{Name: TableProjects, Scope: `t.id = $1`, IDColumn: "id", ImageColumns: []string{"logo_url", "banner_url"}},
	{Name: "project_translations", Scope: `t.project_id = $1`},
	{Name: "external_links", Scope: `t.project_id = $1`, IDColumn: "id", ImageColumns: []string{"image_url"}},
	{Name: "external_link_translations", Scope: `t.external_link_id IN (` + scopeExternalLinks + `)`},

	{Name: "events", Scope: `t.project_id = $1`, IDColumn: "id"},
	{Name: "event_translations", Scope: `t.event_id IN (` + scopeEvents + `)`},

	{Name: TableChallenges, Scope: `t.project_id = $1`, IDColumn: "id", ImageColumns: []string{"image_url"}},
	{Name: "challenge_translations", Scope: `t.challenge_id IN (` + scopeChallenges + `)`},

	{Name: "quizzes", Scope: `t.project_id = $1`, IDColumn: "id", ImageColumns: []string{"image_url"}},
	{Name: "quiz_translations", Scope: `t.quiz_id IN (` + scopeQuizzes + `)`},
	{Name: "quiz_questions", Scope: `t.quiz_id IN (` + scopeQuizzes + `)`, IDColumn: "id", ImageColumns: []string{"image_url", "map_image_url"}},
	{Name: "quiz_question_translations", Scope: `t.question_id IN (` + scopeQuestions + `)`},
	{Name: "quiz_predefined_answers", Scope: `t.question_id IN (` + scopeQuestions + `)`, IDColumn: "id"},
	{Name: "quiz_answer_translations", Scope: `t.answer_id IN (` + scopeAnswers + `)`},

	{Name: "achievements", Scope: `t.project_id = $1`, IDColumn: "id", ImageColumns: []string{"image_pending", "image_completed"}},
	{Name: "achievement_translations", Scope: `t.achievement_id IN (` + scopeAchievements + `)`},
	{Name: "content_achievements", Scope: `t.achievement_id IN (` + scopeAchievements + `)`, IDColumn: "achievement_id"},
	{Name: TableContentAchievementItems, Scope: `t.achievement_id IN (` + scopeAchievements + `)`, IDColumn: "id"},
	{Name: "streak_achievements", Scope: `t.achievement_id IN (` + scopeAchievements + `)`, IDColumn: "achievement_id"},
	{Name: TableStreakAchievementItems, Scope: `t.achievement_id IN (` + scopeAchievements + `)`, IDColumn: "id"},
	{Name: "quiz_achievements", Scope: `t.achievement_id IN (` + scopeAchievements + `)`, IDColumn: "achievement_id"},
	{Name: "quiz_count_achievements", Scope: `t.achievement_id IN (` + scopeAchievements + `)`, IDColumn: "achievement_id"},
	{Name: "quiz_count_achievement_quizzes", Scope: `t.achievement_id IN (` + scopeAchievements + `)`},

	{Name: TableLeaderboardConfigs, Scope: `t.project_id = $1`, IDColumn: "id"},
	{Name: TableWebhooks, Scope: `t.project_id = $1`, IDColumn: "id"},

	{Name: TableConsents, Scope: `t.project_id = $1`, IDColumn: "id"},
	{Name: "consent_translations", Scope: `t.consent_id IN (` + scopeConsents + `)`},
}

// RuntimeTables are tables tied to a project that are deliberately not in the
// bundle: runtime state, personal data, or (teams, super teams) structure the
// export leaves out by decision. The e2e guard test fails when a table that
// references a project-scoped table is in neither list.
var RuntimeTables = []string{
	"users", "churches", "settings", "file_uploads",
	"user_projects", "user_events", "user_roles", "team_members", "teams", "super_teams",
	"user_achievements", "user_challenge_completions", "user_challenge_enrollments",
	"user_content_progress", "user_streak_progress", "user_consent_history", "pending_consent_events",
	"score_journal", "leaderboard_apply_queue",
	"leaderboard_project_persons", "leaderboard_project_teams", "leaderboard_project_superteams", "leaderboard_project_churches",
	"leaderboard_event_persons", "leaderboard_event_teams", "leaderboard_event_superteams", "leaderboard_event_churches",
	"quiz_sessions", "quiz_session_access", "quiz_submissions", "quiz_responses",
	"webhook_logs", "user_feedback", "bulk_jobs",
	"push_subscriptions", "push_notification_preferences", "push_notification_log",
	"auth_sessions", "auth_session_retired_tokens", "gdpr_erasures",
	"external_content_events", "translation_hashes", "phrase_async_jobs",
}

// TableByName returns the registry entry for name.
func TableByName(name string) (Table, bool) {
	for _, t := range Tables {
		if t.Name == name {
			return t, true
		}
	}
	return Table{}, false
}
