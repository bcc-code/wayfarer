package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// Key prefixes for different entity types
// These prefixes enable tag-based invalidation by matching prefix patterns
const (
	// Whole-response GraphQL cache (see graph/api/response_cache.go).
	// Shared entries are identical for every caller; user entries embed the
	// calling user's ID and are dropped on that user's mutations and on user
	// invalidation.
	PrefixGQLResponse       = "gqlresponse:"
	PrefixGQLResponseShared = "gqlresponse:shared:"
	prefixGQLResponseUser   = "gqlresponse:user:"

	// Core entities
	PrefixUser               = "user:"
	PrefixChurch             = "church:"
	PrefixProject            = "project:"
	PrefixEvent              = "event:"
	PrefixTeam               = "team:"
	PrefixSuperTeam          = "superteam:"
	PrefixChallenge          = "challenge:"
	PrefixLeaderboardConfig  = "leaderboardconfig:"
	PrefixProjectLink        = "projectlink:"
	PrefixAchievement        = "achievement:"
	PrefixUserStreakProgress = "userstreakprogress:"
	PrefixQuiz               = "quiz:"
	PrefixQuizSession        = "quizsession:"
	PrefixQuizSubmission     = "quizsubmission:"

	// Relationship/Junction tables
	PrefixUserProjects       = "userprojects:"
	PrefixUserEvents         = "userevents:"
	PrefixTeamMembers        = "teammembers:"
	PrefixUserRoles          = "userroles:"
	PrefixUserIDsByTeam      = "useridsbyteam:"
	PrefixUserIDsBySuperTeam = "useridsbysuperteam:"
	PrefixUserIDsByChurch    = "useridsbychurch:"
	PrefixUserIDsInProject   = "useridsinproject:"

	// Progress tracking
	PrefixUserAchievements         = "userachievements:"
	PrefixUserChallengeCompletions = "userchallenges:"
	PrefixUserChallengeEnrollments = "userchallengeenrollments:"
	PrefixUserContentProgress      = "usercontent:"

	// Computed data
	PrefixLeaderboard           = "leaderboard:"
	PrefixLeaderboardPosition   = "leaderboard:position:"
	PrefixLeaderboardCount      = "leaderboard:count:"
	PrefixTeamMemberLeaderboard = "team:leaderboard:"
	PrefixTeamLeaderboardTags   = "team:leaderboard:tags:"
	PrefixScore                 = "score:"

	// Query results
	PrefixUsersFilter           = "usersfilter:"
	PrefixUsersCount            = "userscount:"
	PrefixProjectsFilter        = "projectsfilter:"
	PrefixProjectsCount         = "projectscount:"
	PrefixEventsFilter          = "eventsfilter:"
	PrefixEventsCount           = "eventscount:"
	PrefixTeamsFilter           = "teamsfilter:"
	PrefixTeamsCount            = "teamscount:"
	PrefixSuperTeamsFilter      = "superteamsfilter:"
	PrefixSuperTeamsCount       = "superteamscount:"
	PrefixAchievementsFilter    = "achievementsfilter:"
	PrefixAchievementsCount     = "achievementscount:"
	PrefixChallengesFilter      = "challengesfilter:"
	PrefixChallengesCount       = "challengescount:"
	PrefixChurchesFilter        = "churchesfilter:"
	PrefixChurchesCount         = "churchescount:"
	PrefixQuizzesFilter         = "quizzesfilter:"
	PrefixQuizzesCount          = "quizzescount:"
	PrefixQuizSubmissionsFilter = "quizsubmissionsfilter:"
	PrefixQuizSubmissionsCount  = "quizsubmissionscount:"

	// Permissions/Roles
	PrefixHasRole          = "hasrole:"
	PrefixHasRoleInChurch  = "hasroleinchurch:"
	PrefixHasRoleInProject = "hasroleinproject:"
	PrefixHasRoleInTeam    = "hasroleinteam:"

	// Translations
	PrefixTranslation = "translation:"

	// Consents
	PrefixConsent        = "consent:"
	PrefixUserConsents   = "userconsents:"
	PrefixLatestConsents = "latestconsents"

	// Reverse lookups
	PrefixUserByPersonUUID = "user:personuuid:"

	// External content
	PrefixExternalContent        = "externalcontent:"
	PrefixExternalContentsFilter = "externalcontentsfilter:"
	PrefixExternalContentsCount  = "externalcontentscount:"

	// File uploads
	PrefixFileUpload         = "fileupload:"
	PrefixImageMetadataByURL = "imagemetadata:url:"

	// Score journal
	PrefixScoreJournal = "scorejournal:"

	// User project points (myPoints field)
	PrefixUserProjectPoints = "userprojectpoints:"

	// Active challenges count per user+project
	PrefixActiveChallengesCount = "activechallengescount:"

	// Per-user lookup caches for hot per-request queries
	PrefixUserTeamInProject      = "userteam:"
	PrefixUserEnrolledChallenges = "userenrolledchallenges:"
	PrefixUserQuizSessionAccess  = "userquizaccess:"
	PrefixUserActiveQuizSession  = "useractivesession:"
)

// Key builders for different entity types

// UserKey builds a cache key for a user by ID
func UserKey(userID string) string {
	return PrefixUser + userID
}

// UserByPersonUUIDKey builds a cache key for looking up a user by person UUID
func UserByPersonUUIDKey(personUUID string) string {
	return PrefixUserByPersonUUID + personUUID
}

// ChurchKey builds a cache key for a church by ID
func ChurchKey(churchID string) string {
	return PrefixChurch + churchID
}

// ProjectKey builds a cache key for a project by ID
func ProjectKey(projectID string) string {
	return PrefixProject + projectID
}

// ProjectsByUserKey builds a cache key for projects associated with a user
func ProjectsByUserKey(userID string) string {
	return PrefixUserProjects + userID
}

// EventsByUserKey builds a cache key for events associated with a user
func EventsByUserKey(userID string) string {
	return PrefixUserEvents + userID
}

// TeamsByUserKey builds a cache key for teams associated with a user
func TeamsByUserKey(userID string) string {
	return PrefixTeamMembers + userID
}

// TeamMemberLeaderboardKey builds a cache key for team member leaderboard
func TeamMemberLeaderboardKey(teamID string) string {
	return PrefixTeamMemberLeaderboard + teamID
}

// TeamMemberLeaderboardTagsKey builds a cache key for user-specific leaderboard tags
// Deprecated: Use TeamMemberLeaderboardTeamLeadTagsKey for viewer-independent TEAM_LEAD tags
func TeamMemberLeaderboardTagsKey(teamID, userID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixTeamLeaderboardTags, teamID, userID)
}

// TeamMemberLeaderboardTeamLeadTagsKey builds a cache key for team lead tags (viewer-independent)
// TEAM_LEAD tags only depend on the entry user's role, not who is viewing
func TeamMemberLeaderboardTeamLeadTagsKey(teamID string) string {
	return fmt.Sprintf("%steamlead:%s", PrefixTeamLeaderboardTags, teamID)
}

// TeamsBySuperTeamKey builds a cache key for teams associated with a super team
func TeamsBySuperTeamKey(superTeamID string) string {
	return fmt.Sprintf("%s:superteam:%s", PrefixTeam, superTeamID)
}

// SuperTeamsByUserKey builds a cache key for super teams associated with a user
func SuperTeamsByUserKey(userID string) string {
	return fmt.Sprintf("%s%s", PrefixSuperTeam, userID)
}

// EventKey builds a cache key for an event by ID
func EventKey(eventID string) string {
	return PrefixEvent + eventID
}

// EventsByProjectKey builds a cache key for events in a project
func EventsByProjectKey(projectID string) string {
	return fmt.Sprintf("%s:project:%s", PrefixEvent, projectID)
}

// TeamKey builds a cache key for a team by ID
func TeamKey(teamID string) string {
	return PrefixTeam + teamID
}

// TeamsByProjectKey builds a cache key for teams in a project
func TeamsByProjectKey(projectID string) string {
	return fmt.Sprintf("%s:project:%s", PrefixTeam, projectID)
}

// SuperTeamKey builds a cache key for a super team by ID
func SuperTeamKey(superTeamID string) string {
	return PrefixSuperTeam + superTeamID
}

// SuperTeamsByProjectKey builds a cache key for super teams in a project
func SuperTeamsByProjectKey(projectID string) string {
	return fmt.Sprintf("%s:project:%s", PrefixSuperTeam, projectID)
}

// ChallengeKey builds a cache key for a challenge by ID
func ChallengeKey(challengeID string) string {
	return PrefixChallenge + challengeID
}

// ChallengesByProjectKey builds a cache key for challenges in a project
func ChallengesByProjectKey(projectID string) string {
	return fmt.Sprintf("%s:project:%s", PrefixChallenge, projectID)
}

// ChallengesByEventKey builds a cache key for challenges in an event
func ChallengesByEventKey(eventID string) string {
	return fmt.Sprintf("%s:event:%s", PrefixChallenge, eventID)
}

// LeaderboardConfigKey builds a cache key for a leaderboard config by ID
func LeaderboardConfigKey(configID string) string {
	return PrefixLeaderboardConfig + configID
}

// LeaderboardConfigsByProjectKey builds a cache key for leaderboard configs in a project
func LeaderboardConfigsByProjectKey(projectID string) string {
	return fmt.Sprintf("%s:project:%s", PrefixLeaderboardConfig, projectID)
}

// LeaderboardConfigsByEventKey builds a cache key for leaderboard configs in an event
func LeaderboardConfigsByEventKey(eventID string) string {
	return fmt.Sprintf("%s:event:%s", PrefixLeaderboardConfig, eventID)
}

// ProjectLinksByProjectKey builds a cache key for the links of a project.
// The ":project:" segment also registers the entry under the project tag, so
// InvalidateProject clears it too.
func ProjectLinksByProjectKey(projectID string) string {
	return fmt.Sprintf("%s:project:%s", PrefixProjectLink, projectID)
}

// AchievementKey builds a cache key for an achievement by ID
func AchievementKey(achievementID string) string {
	return PrefixAchievement + achievementID
}

// AchievementsByProjectKey builds a cache key for achievements in a project
func AchievementsByProjectKey(projectID string) string {
	return fmt.Sprintf("%s:project:%s", PrefixAchievement, projectID)
}

// ContentItemsByAchievementKey builds a cache key for content items by achievement ID
func ContentItemsByAchievementKey(achievementID string) string {
	return fmt.Sprintf("%s:items:%s", PrefixAchievement, achievementID)
}

// ContentItemCountKey builds a cache key for content item count by achievement ID
func ContentItemCountKey(achievementID string) string {
	return fmt.Sprintf("%s:itemcount:%s", PrefixAchievement, achievementID)
}

// UserContentProgressKey builds a cache key for user content progress
func UserContentProgressKey(userID, achievementID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixUserContentProgress, userID, achievementID)
}

// StreakItemsByAchievementKey builds a cache key for streak items by achievement ID
func StreakItemsByAchievementKey(achievementID string) string {
	return fmt.Sprintf("%s:streakitems:%s", PrefixAchievement, achievementID)
}

// QuizCountQuizzesByAchievementKey builds a cache key for a quiz count achievement's quiz list
func QuizCountQuizzesByAchievementKey(achievementID string) string {
	return fmt.Sprintf("%s:quizcountquizzes:%s", PrefixAchievement, achievementID)
}

// UserStreakProgressKey builds a cache key for user streak progress
func UserStreakProgressKey(userID, achievementID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixUserStreakProgress, userID, achievementID)
}

// QuizKey builds a cache key for a quiz by ID
func QuizKey(quizID string) string {
	return PrefixQuiz + quizID
}

// QuizByChallengeKey builds a cache key for a quiz by challenge ID
func QuizByChallengeKey(challengeID string) string {
	return fmt.Sprintf("%schallenge:%s", PrefixQuiz, challengeID)
}

// QuizzesByProjectKey builds a cache key for quizzes in a project
func QuizzesByProjectKey(projectID string) string {
	return fmt.Sprintf("%s:project:%s", PrefixQuiz, projectID)
}

// QuizzesByEventKey builds a cache key for quizzes in an event
func QuizzesByEventKey(eventID string) string {
	return fmt.Sprintf("%s:event:%s", PrefixQuiz, eventID)
}

// QuizSessionKey builds a cache key for a quiz session by ID
func QuizSessionKey(sessionID string) string {
	return PrefixQuizSession + sessionID
}

// UserActiveQuizSessionKey builds a cache key for the user's active (visible)
// session for a quiz
func UserActiveQuizSessionKey(userID, quizID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixUserActiveQuizSession, userID, quizID)
}

// QuizSubmissionKey builds a cache key for a quiz submission by ID
func QuizSubmissionKey(submissionID string) string {
	return PrefixQuizSubmission + submissionID
}

// QuizSubmissionsByUserKey builds a cache key for quiz submissions by user
func QuizSubmissionsByUserKey(userID string) string {
	return fmt.Sprintf("%s:user:%s", PrefixQuizSubmission, userID)
}

// QuizSubmissionsByQuizKey builds a cache key for quiz submissions by quiz
func QuizSubmissionsByQuizKey(quizID string) string {
	return fmt.Sprintf("%s:quiz:%s", PrefixQuizSubmission, quizID)
}

// QuizQuestionsByQuizKey builds a cache key for questions in a quiz
func QuizQuestionsByQuizKey(quizID string) string {
	return fmt.Sprintf("%squestions:%s", PrefixQuiz, quizID)
}

// QuizIDByQuestionKey builds a cache key for the quiz a question belongs to.
// A question never moves to another quiz, so the entry is never invalidated.
func QuizIDByQuestionKey(questionID string) string {
	return fmt.Sprintf("%squizid-by-question:%s", PrefixQuiz, questionID)
}

// QuizAnswersByQuestionKey builds a cache key for predefined answers by question
func QuizAnswersByQuestionKey(questionID string) string {
	return fmt.Sprintf("%sanswers:%s", PrefixQuiz, questionID)
}

// QuizAchievementsByQuizKey builds a cache key for the quiz achievement criteria of a quiz
func QuizAchievementsByQuizKey(quizID string) string {
	return fmt.Sprintf("%squizachievements:%s", PrefixQuiz, quizID)
}

// QuizCountAchievementIDsByQuizKey builds a cache key for the quiz count achievements listing a quiz
func QuizCountAchievementIDsByQuizKey(quizID string) string {
	return fmt.Sprintf("%squizcountachievements:%s", PrefixQuiz, quizID)
}

// QuizResponsesBySubmissionKey builds a cache key for responses by submission
func QuizResponsesBySubmissionKey(submissionID string) string {
	return fmt.Sprintf("%sresponses:%s", PrefixQuizSubmission, submissionID)
}

// UserAchievementTimestampKey builds a cache key for user achievement timestamp (achievedAt)
func UserAchievementTimestampKey(userID string, achievementID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixUserAchievements, userID, achievementID)
}

// UserAchievementCelebratedTimestampKey builds a cache key for user achievement celebrated timestamp (celebratedAt)
func UserAchievementCelebratedTimestampKey(userID string, achievementID string) string {
	return fmt.Sprintf("%scelebrated:%s:%s", PrefixUserAchievements, userID, achievementID)
}

// UserChallengeEnrollmentKey builds a cache key for user challenge enrollment timestamp
func UserChallengeEnrollmentKey(userID string, challengeID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixUserChallengeEnrollments, userID, challengeID)
}

// UserChallengeCompletionKey builds a cache key for user challenge completion timestamp
func UserChallengeCompletionKey(userID string, challengeID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixUserChallengeCompletions, userID, challengeID)
}

// ActiveChallengesCountKey builds a cache key for the active challenges count per user+project
func ActiveChallengesCountKey(userID string, projectID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixActiveChallengesCount, userID, projectID)
}

// UserTeamInProjectKey builds a cache key for the user's team ID in a project (myTeam field).
// The value is the team ID only; team details are cached separately under TeamKey.
func UserTeamInProjectKey(userID string, projectID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixUserTeamInProject, userID, projectID)
}

// UserEnrolledChallengesKey builds a cache key for the user's enrolled challenge IDs in a project
func UserEnrolledChallengesKey(userID string, projectID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixUserEnrolledChallenges, userID, projectID)
}

// UserQuizSessionAccessKey builds a cache key for the quiz IDs a user has session access to in a project
func UserQuizSessionAccessKey(userID string, projectID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixUserQuizSessionAccess, userID, projectID)
}

// TeamMembersByTeamKey builds a cache key for team members
func TeamMembersByTeamKey(teamID string) string {
	return PrefixTeamMembers + teamID
}

// UsersByTeamKey builds a cache key for users in a team
func UsersByTeamKey(teamID string) string {
	return fmt.Sprintf("%s:team:%s", PrefixUser, teamID)
}

// UserIDsByTeamKey builds a cache key for user IDs in a team
func UserIDsByTeamKey(teamID string) string {
	return PrefixUserIDsByTeam + teamID
}

// UserIDsBySuperTeamKey builds a cache key for user IDs in a super team
func UserIDsBySuperTeamKey(superTeamID string) string {
	return PrefixUserIDsBySuperTeam + superTeamID
}

// UserIDsByChurchInProjectKey builds a cache key for user IDs by church in a project
func UserIDsByChurchInProjectKey(churchID, projectID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixUserIDsByChurch, churchID, projectID)
}

// UserIDsInProjectKey builds a cache key for user IDs in a project
func UserIDsInProjectKey(projectID string) string {
	return PrefixUserIDsInProject + projectID
}

// UserRolesKey builds a cache key for user roles
func UserRolesKey(userID string) string {
	return PrefixUserRoles + userID
}

// FileUploadKey builds a cache key for a file upload by ID
func FileUploadKey(fileUploadID string) string {
	return PrefixFileUpload + fileUploadID
}

// ImageMetadataByURLKey builds a cache key for image metadata by URL
func ImageMetadataByURLKey(url string) string {
	return PrefixImageMetadataByURL + url
}

// Tag extraction helpers for invalidation

// ExtractProjectTag extracts project ID from a key for tag-based invalidation
// For keys like "challenge:project:PROJ123:CH456", extracts "PROJ123"
func ExtractProjectTag(key string) (string, bool) {
	if strings.Contains(key, ":project:") {
		parts := strings.Split(key, ":project:")
		if len(parts) == 2 {
			// parts[1] may contain more segments (e.g., "PROJ123:CH456")
			// Extract just the project ID (first segment)
			idParts := strings.SplitN(parts[1], ":", 2)
			return idParts[0], true
		}
	}
	// Check if key is a direct project key
	if strings.HasPrefix(key, PrefixProject) {
		return strings.TrimPrefix(key, PrefixProject), true
	}
	return "", false
}

// ExtractEventTag extracts event ID from a key for tag-based invalidation
// For keys like "challenge:event:EV123:CH456", extracts "EV123"
func ExtractEventTag(key string) (string, bool) {
	if strings.Contains(key, ":event:") {
		parts := strings.Split(key, ":event:")
		if len(parts) == 2 {
			// parts[1] may contain more segments (e.g., "EV123:CH456")
			// Extract just the event ID (first segment)
			idParts := strings.SplitN(parts[1], ":", 2)
			return idParts[0], true
		}
	}
	if strings.HasPrefix(key, PrefixEvent) {
		return strings.TrimPrefix(key, PrefixEvent), true
	}
	return "", false
}

// ExtractUserTag extracts user ID from a key for tag-based invalidation
func ExtractUserTag(key string) (string, bool) {
	// Check for direct user keys
	if strings.HasPrefix(key, PrefixUser) {
		return strings.TrimPrefix(key, PrefixUser), true
	}
	// Check for user-prefixed relationship and progress keys
	// For composite keys like "usercontent:{userID}:{achievementID}", extract just the userID
	prefixes := []string{
		PrefixUserProjects, PrefixUserEvents, PrefixUserRoles,
		PrefixUserContentProgress, PrefixUserAchievements,
		PrefixUserStreakProgress, PrefixUserChallengeEnrollments,
		PrefixUserChallengeCompletions, PrefixUserConsents,
		PrefixUserProjectPoints, PrefixActiveChallengesCount,
		PrefixUserTeamInProject, PrefixUserEnrolledChallenges,
		PrefixUserQuizSessionAccess, PrefixUserActiveQuizSession,
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(key, prefix) {
			remainder := strings.TrimPrefix(key, prefix)
			// For composite keys, extract just the user ID (first segment)
			if idx := strings.Index(remainder, ":"); idx > 0 {
				return remainder[:idx], true
			}
			return remainder, true
		}
	}
	return "", false
}

// UsersFilterKey builds a cache key for filtered users query results
// Takes a map of filter parameters and generates a deterministic hash
func UsersFilterKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixUsersFilter + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16] // Use first 16 chars of hash

	return PrefixUsersFilter + hashStr
}

// UsersCountKey builds a cache key for filtered users count query results
// Takes the same parameters as UsersFilterKey to ensure consistency
func UsersCountKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixUsersCount + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16] // Use first 16 chars of hash

	return PrefixUsersCount + hashStr
}

// HasRoleKey builds a cache key for HasRole checks
func HasRoleKey(userID string, role string) string {
	return fmt.Sprintf("%s%s:%s", PrefixHasRole, userID, role)
}

// HasRoleInChurchKey builds a cache key for HasRoleInChurch checks
func HasRoleInChurchKey(userID string, role string, churchID string) string {
	return fmt.Sprintf("%s%s:%s:%s", PrefixHasRoleInChurch, userID, role, churchID)
}

// HasRoleInProjectKey builds a cache key for HasRoleInProject checks
func HasRoleInProjectKey(userID string, role string, projectID string) string {
	return fmt.Sprintf("%s%s:%s:%s", PrefixHasRoleInProject, userID, role, projectID)
}

// HasRoleInTeamKey builds a cache key for HasRoleInTeam checks
func HasRoleInTeamKey(userID string, role string, teamID string) string {
	return fmt.Sprintf("%s%s:%s:%s", PrefixHasRoleInTeam, userID, role, teamID)
}

// ProjectsFilterKey builds a cache key for filtered projects query results
func ProjectsFilterKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixProjectsFilter + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixProjectsFilter + hashStr
}

// ProjectsCountKey builds a cache key for filtered projects count query results
func ProjectsCountKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixProjectsCount + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixProjectsCount + hashStr
}

// EventsFilterKey builds a cache key for filtered events query results
func EventsFilterKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixEventsFilter + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixEventsFilter + hashStr
}

// EventsCountKey builds a cache key for filtered events count query results
func EventsCountKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixEventsCount + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixEventsCount + hashStr
}

// TeamsFilterKey builds a cache key for filtered teams query results
func TeamsFilterKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixTeamsFilter + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixTeamsFilter + hashStr
}

// TeamsCountKey builds a cache key for filtered teams count query results
func TeamsCountKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixTeamsCount + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixTeamsCount + hashStr
}

// SuperTeamsFilterKey builds a cache key for filtered super teams query results
func SuperTeamsFilterKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixSuperTeamsFilter + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixSuperTeamsFilter + hashStr
}

// SuperTeamsCountKey builds a cache key for filtered super teams count query results
func SuperTeamsCountKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixSuperTeamsCount + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixSuperTeamsCount + hashStr
}

// AchievementsFilterKey builds a cache key for filtered achievements query results
func AchievementsFilterKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixAchievementsFilter + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixAchievementsFilter + hashStr
}

// AchievementsCountKey builds a cache key for filtered achievements count query results
func AchievementsCountKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixAchievementsCount + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixAchievementsCount + hashStr
}

func ChallengesFilterKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixChallengesFilter + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixChallengesFilter + hashStr
}

func ChallengesCountKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixChallengesCount + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixChallengesCount + hashStr
}

// ChurchesFilterKey builds a cache key for filtered churches query results
func ChurchesFilterKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixChurchesFilter + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixChurchesFilter + hashStr
}

// ChurchesCountKey builds a cache key for filtered churches count query results
func ChurchesCountKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixChurchesCount + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixChurchesCount + hashStr
}

// LeaderboardKey builds a cache key for leaderboard query results (user-agnostic)
// context: "project" or "event"
// contextID: project ID or event ID
// entityType: "persons", "teams", "superteams", or "churches"
// params: filter parameters
// page: pagination cursor/offset identifier
func LeaderboardKey(context, contextID, entityType string, params map[string]string, page string) string {
	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for shorter key
	paramsHash := ""
	if builder.Len() > 0 {
		hash := sha256.Sum256([]byte(builder.String()))
		paramsHash = hex.EncodeToString(hash[:])[:16]
	} else {
		paramsHash = "all"
	}

	return fmt.Sprintf("%s%s:%s:%s:%s:%s", PrefixLeaderboard, context, contextID, entityType, paramsHash, page)
}

// LeaderboardPositionKey builds a cache key for user-specific leaderboard position
// context: "project" or "event"
// contextID: project ID or event ID
// entityType: "persons", "teams", "superteams", or "churches"
// params: filter parameters
// userID: current user's ID
func LeaderboardPositionKey(context, contextID, entityType string, params map[string]string, userID string) string {
	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for shorter key
	paramsHash := ""
	if builder.Len() > 0 {
		hash := sha256.Sum256([]byte(builder.String()))
		paramsHash = hex.EncodeToString(hash[:])[:16]
	} else {
		paramsHash = "all"
	}

	return fmt.Sprintf("%s%s:%s:%s:%s:%s", PrefixLeaderboardPosition, context, contextID, entityType, paramsHash, userID)
}

// LeaderboardCountKey builds a cache key for leaderboard total count (user-agnostic)
// context: "project" or "event"
// contextID: project ID or event ID
// entityType: "persons", "teams", "superteams", or "churches"
// params: filter parameters
func LeaderboardCountKey(context, contextID, entityType string, params map[string]string) string {
	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for shorter key
	paramsHash := ""
	if builder.Len() > 0 {
		hash := sha256.Sum256([]byte(builder.String()))
		paramsHash = hex.EncodeToString(hash[:])[:16]
	} else {
		paramsHash = "all"
	}

	return fmt.Sprintf("%s%s:%s:%s:%s", PrefixLeaderboardCount, context, contextID, entityType, paramsHash)
}

// FullLeaderboardKey builds a cache key for full leaderboard results (no pagination)
// context: "project" or "event"
// contextID: project ID or event ID
// entityType: "persons", "teams", "superteams", or "churches"
// params: filter parameters (includes all filters like churchId, gender, age, score range, etc.)
func FullLeaderboardKey(context, contextID, entityType string, params map[string]string) string {
	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for shorter key
	paramsHash := ""
	if builder.Len() > 0 {
		hash := sha256.Sum256([]byte(builder.String()))
		paramsHash = hex.EncodeToString(hash[:])[:16]
	} else {
		paramsHash = "all"
	}

	return fmt.Sprintf("%sfull:%s:%s:%s:%s", PrefixLeaderboard, context, contextID, entityType, paramsHash)
}

// TranslationKey builds a cache key for a translation
// entityType: "project", "event", "team", "challenge", etc.
// entityID: the ID of the entity being translated
// langCode: the language code (e.g., "no", "de", "fr")
func TranslationKey(entityType, entityID, langCode string) string {
	return fmt.Sprintf("%s%s:%s:%s", PrefixTranslation, entityType, entityID, langCode)
}

// ConsentKey builds a cache key for a consent by ID
func ConsentKey(consentID string) string {
	return PrefixConsent + consentID
}

// UserConsentsKey builds a cache key for a user's accepted consents
func UserConsentsKey(userID string) string {
	return PrefixUserConsents + userID
}

// LatestConsentsKey builds a cache key for a project's consents, plus global ones
func LatestConsentsKey(projectID string) string {
	return PrefixLatestConsents + ":" + projectID
}

// ExternalContentKey builds a cache key for external content by ID
func ExternalContentKey(id string) string {
	return PrefixExternalContent + id
}

// ExternalContentsFilterKey builds a cache key for filtered external content list
func ExternalContentsFilterKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixExternalContentsFilter + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixExternalContentsFilter + hashStr
}

// ExternalContentsCountKey builds a cache key for external content count
func ExternalContentsCountKey(params map[string]string) string {
	if len(params) == 0 {
		return PrefixExternalContentsCount + "all"
	}

	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build deterministic string from sorted key-value pairs
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
	}

	// Hash the parameter string for a shorter key
	hash := sha256.Sum256([]byte(builder.String()))
	hashStr := hex.EncodeToString(hash[:])[:16]

	return PrefixExternalContentsCount + hashStr
}

// ExternalContentTranslationsKey builds a cache key for external content translations
func ExternalContentTranslationsKey(externalContentID string) string {
	return fmt.Sprintf("%stranslations:%s", PrefixExternalContent, externalContentID)
}

// ScoreJournalKey builds a cache key for a score journal entry by ID
func ScoreJournalKey(id string) string {
	return PrefixScoreJournal + id
}

// UserProjectPointsKey builds a cache key for a user's points in a project (myPoints field)
func UserProjectPointsKey(userID, projectID string) string {
	return fmt.Sprintf("%s%s:%s", PrefixUserProjectPoints, userID, projectID)
}

// GQLResponseUserPrefix builds the per-user response-cache key prefix. All of
// a user's whole-response entries live under it, so a single DeletePrefix
// drops them (on the user's own mutations and on user invalidation).
func GQLResponseUserPrefix(userID string) string {
	return prefixGQLResponseUser + userID + ":"
}
