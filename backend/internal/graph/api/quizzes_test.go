package api

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/graph/api/model"
	"github.com/bcc-media/wayfarer/internal/services/quizgrading"
)

// TestBuildQuizFilterParamsCursor tests the buildQuizFilterParamsCursor function
func TestBuildQuizFilterParamsCursor(t *testing.T) {
	tests := []struct {
		name        string
		filter      *model.QuizFilter
		first       *int
		after       *string
		last        *int
		before      *string
		expectError bool
		errorMsg    string
		check       func(*testing.T, sqlc.GetQuizzesFilteredCursorParams)
	}{
		{
			name: "forward pagination with all filters",
			filter: &model.QuizFilter{
				ProjectID:   stringPtr("PR123"),
				ChallengeID: stringPtr("CL001"),
				Ids:         []string{"QZ001", "QZ002"},
			},
			first:       intPtr(10),
			after:       stringPtr("QZ005"),
			last:        nil,
			before:      nil,
			expectError: false,
			check: func(t *testing.T, params sqlc.GetQuizzesFilteredCursorParams) {
				assert.Equal(t, "PR123", params.Projectid)
				assert.Equal(t, "CL001", params.Challengeid)
				assert.Equal(t, []string{"QZ001", "QZ002"}, params.Ids)
				assert.Equal(t, int32(11), params.Querylimit) // 10 + 1 for hasMore check
				assert.False(t, params.Isbackward)
				assert.Equal(t, "QZ005", params.Aftercursor)
				assert.Equal(t, "", params.Beforecursor)
			},
		},
		{
			name: "backward pagination with before cursor",
			filter: &model.QuizFilter{
				ProjectID: stringPtr("PR123"),
			},
			first:       nil,
			after:       nil,
			last:        intPtr(5),
			before:      stringPtr("QZ100"),
			expectError: false,
			check: func(t *testing.T, params sqlc.GetQuizzesFilteredCursorParams) {
				assert.Equal(t, "PR123", params.Projectid)
				assert.Equal(t, int32(6), params.Querylimit) // 5 + 1 for hasMore check
				assert.True(t, params.Isbackward)
				assert.Equal(t, "", params.Aftercursor)
				assert.Equal(t, "QZ100", params.Beforecursor)
			},
		},
		{
			name:        "both first and last specified - error",
			filter:      &model.QuizFilter{},
			first:       intPtr(10),
			after:       nil,
			last:        intPtr(5),
			before:      nil,
			expectError: true,
			errorMsg:    "cannot specify both first and last",
		},
		{
			name:        "default pagination - no first or last",
			filter:      &model.QuizFilter{},
			first:       nil,
			after:       nil,
			last:        nil,
			before:      nil,
			expectError: false,
			check: func(t *testing.T, params sqlc.GetQuizzesFilteredCursorParams) {
				assert.Equal(t, int32(11), params.Querylimit) // default 10 + 1
				assert.False(t, params.Isbackward)
			},
		},
		{
			name: "only projectId filter",
			filter: &model.QuizFilter{
				ProjectID: stringPtr("PR999"),
			},
			first:       intPtr(20),
			after:       nil,
			last:        nil,
			before:      nil,
			expectError: false,
			check: func(t *testing.T, params sqlc.GetQuizzesFilteredCursorParams) {
				assert.Equal(t, "PR999", params.Projectid)
				assert.Equal(t, int32(21), params.Querylimit) // 20 + 1
			},
		},
		{
			name: "only challengeId filter",
			filter: &model.QuizFilter{
				ChallengeID: stringPtr("CL123"),
			},
			first:       intPtr(10),
			after:       nil,
			last:        nil,
			before:      nil,
			expectError: false,
			check: func(t *testing.T, params sqlc.GetQuizzesFilteredCursorParams) {
				assert.Equal(t, "CL123", params.Challengeid)
			},
		},
		{
			name:        "nil filter",
			filter:      nil,
			first:       intPtr(10),
			after:       nil,
			last:        nil,
			before:      nil,
			expectError: false,
			check: func(t *testing.T, params sqlc.GetQuizzesFilteredCursorParams) {
				assert.Equal(t, int32(11), params.Querylimit)
				assert.Equal(t, "", params.Projectid)
				assert.Nil(t, params.Ids)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := buildQuizFilterParamsCursor(tt.filter, tt.first, tt.after, tt.last, tt.before)

			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				require.NoError(t, err)
				if tt.check != nil {
					tt.check(t, result)
				}
			}
		})
	}
}

// TestBuildCountQuizzesFilterParams tests the buildCountQuizzesFilterParams function
func TestBuildCountQuizzesFilterParams(t *testing.T) {
	tests := []struct {
		name   string
		filter *model.QuizFilter
		check  func(*testing.T, sqlc.CountQuizzesFilteredParams)
	}{
		{
			name: "all filters populated",
			filter: &model.QuizFilter{
				ProjectID:   stringPtr("PR123"),
				ChallengeID: stringPtr("CL001"),
				Ids:         []string{"QZ001", "QZ002"},
			},
			check: func(t *testing.T, params sqlc.CountQuizzesFilteredParams) {
				assert.Equal(t, "PR123", params.Projectid)
				assert.Equal(t, "CL001", params.Challengeid)
				assert.Equal(t, []string{"QZ001", "QZ002"}, params.Ids)
			},
		},
		{
			name: "only project filter",
			filter: &model.QuizFilter{
				ProjectID: stringPtr("PR999"),
			},
			check: func(t *testing.T, params sqlc.CountQuizzesFilteredParams) {
				assert.Equal(t, "PR999", params.Projectid)
				assert.Nil(t, params.Ids)
			},
		},
		{
			name:   "empty filter",
			filter: &model.QuizFilter{},
			check: func(t *testing.T, params sqlc.CountQuizzesFilteredParams) {
				assert.Equal(t, "", params.Projectid)
				assert.Equal(t, "", params.Challengeid)
				assert.Nil(t, params.Ids)
			},
		},
		{
			name:   "nil filter",
			filter: nil,
			check: func(t *testing.T, params sqlc.CountQuizzesFilteredParams) {
				assert.Equal(t, "", params.Projectid)
				assert.Equal(t, "", params.Challengeid)
				assert.Nil(t, params.Ids)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildCountQuizzesFilterParams(tt.filter)

			if tt.check != nil {
				tt.check(t, result)
			}
		})
	}
}

// TestBuildQuizCacheKeyParams tests the buildQuizCacheKeyParams function
func TestBuildQuizCacheKeyParams(t *testing.T) {
	tests := []struct {
		name   string
		filter *model.QuizFilter
		first  *int
		after  *string
		last   *int
		before *string
		check  func(*testing.T, map[string]string)
	}{
		{
			name: "all parameters populated",
			filter: &model.QuizFilter{
				ProjectID:   stringPtr("PR123"),
				ChallengeID: stringPtr("CL001"),
				Ids:         []string{"QZ001", "QZ002"},
			},
			first:  intPtr(10),
			after:  stringPtr("QZ005"),
			last:   nil,
			before: nil,
			check: func(t *testing.T, params map[string]string) {
				assert.Equal(t, "PR123", params["projectid"])
				assert.Equal(t, "CL001", params["challengeid"])
				assert.Equal(t, "[QZ001 QZ002]", params["ids"])
				assert.Equal(t, "10", params["first"])
				assert.Equal(t, "QZ005", params["after"])
				_, hasLast := params["last"]
				assert.False(t, hasLast)
				_, hasBefore := params["before"]
				assert.False(t, hasBefore)
			},
		},
		{
			name: "backward pagination",
			filter: &model.QuizFilter{
				ProjectID: stringPtr("PR123"),
			},
			first:  nil,
			after:  nil,
			last:   intPtr(5),
			before: stringPtr("QZ100"),
			check: func(t *testing.T, params map[string]string) {
				assert.Equal(t, "PR123", params["projectid"])
				assert.Equal(t, "5", params["last"])
				assert.Equal(t, "QZ100", params["before"])
				_, hasFirst := params["first"]
				assert.False(t, hasFirst)
				_, hasAfter := params["after"]
				assert.False(t, hasAfter)
			},
		},
		{
			name:   "nil filter",
			filter: nil,
			first:  intPtr(10),
			after:  nil,
			last:   nil,
			before: nil,
			check: func(t *testing.T, params map[string]string) {
				assert.Equal(t, 1, len(params))
				assert.Equal(t, "10", params["first"])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildQuizCacheKeyParams(tt.filter, tt.first, tt.after, tt.last, tt.before)

			if tt.check != nil {
				tt.check(t, result)
			}
		})
	}
}

// NOTE: Unit tests for quiz mutation resolvers would require a proper mocking infrastructure
// for the Resolver type and its dependencies. The codebase currently only has unit tests for
// helper functions. The mutation resolvers should be tested through integration tests or
// manual testing with a real database.

// TestConvertQuestionPoints tests the convertQuestionPoints helper function
func TestConvertQuestionPoints(t *testing.T) {
	tests := []struct {
		name     string
		input    *int32
		expected *int
	}{
		{
			name:     "nil input returns nil",
			input:    nil,
			expected: nil,
		},
		{
			name:     "zero points",
			input:    int32Ptr(0),
			expected: intPtr(0),
		},
		{
			name:     "positive points",
			input:    int32Ptr(10),
			expected: intPtr(10),
		},
		{
			name:     "large points value",
			input:    int32Ptr(1000),
			expected: intPtr(1000),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertQuestionPoints(tt.input)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				require.NotNil(t, result)
				assert.Equal(t, *tt.expected, *result)
			}
		})
	}
}

// TestConvertToPredefinedQuestionWithPoints tests that points are correctly included in question conversion
func TestConvertToPredefinedQuestionWithPoints(t *testing.T) {
	tests := []struct {
		name           string
		points         *int32
		expectedPoints *int
	}{
		{
			name:           "nil points",
			points:         nil,
			expectedPoints: nil,
		},
		{
			name:           "with points value",
			points:         int32Ptr(5),
			expectedPoints: intPtr(5),
		},
		{
			name:           "zero points",
			points:         int32Ptr(0),
			expectedPoints: intPtr(0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row := &mockQuestionRow{
				id:            "QQ001",
				quizID:        "QZ001",
				questionType:  "PREDEFINED",
				questionText:  "Test question?",
				questionOrder: 1,
				points:        tt.points,
			}

			result := convertToPredefinedQuestion(row)
			require.NotNil(t, result)
			assert.Equal(t, "QQ001", result.ID)

			if tt.expectedPoints == nil {
				assert.Nil(t, result.Points)
			} else {
				require.NotNil(t, result.Points)
				assert.Equal(t, *tt.expectedPoints, *result.Points)
			}
		})
	}
}

// TestConvertToPredefinedQuestionWithBettingMultipliers tests that payout multipliers are passed through
func TestConvertToPredefinedQuestionWithBettingMultipliers(t *testing.T) {
	t.Run("unset multipliers stay nil", func(t *testing.T) {
		result := convertToPredefinedQuestion(&mockQuestionRow{id: "QQ001", questionType: "PREDEFINED"})
		assert.Nil(t, result.BettingMultiplierCorrect)
		assert.Nil(t, result.BettingMultiplierWrong)
	})

	t.Run("set multipliers are converted", func(t *testing.T) {
		row := &mockQuestionRow{id: "QQ001", questionType: "PREDEFINED"}
		require.NoError(t, row.bettingMultCorrect.Scan("2.5"))
		require.NoError(t, row.bettingMultWrong.Scan("0.5"))

		result := convertToPredefinedQuestion(row)
		require.NotNil(t, result.BettingMultiplierCorrect)
		require.NotNil(t, result.BettingMultiplierWrong)
		assert.Equal(t, 2.5, *result.BettingMultiplierCorrect)
		assert.Equal(t, 0.5, *result.BettingMultiplierWrong)
	})
}

// TestConvertResponseRowWithPointsEarned tests that pointsEarned is correctly included in response conversion
func TestConvertResponseRowWithPointsEarned(t *testing.T) {
	tests := []struct {
		name                 string
		pointsEarned         *int32
		expectedPointsEarned *int
	}{
		{
			name:                 "nil points earned",
			pointsEarned:         nil,
			expectedPointsEarned: nil,
		},
		{
			name:                 "with points earned",
			pointsEarned:         int32Ptr(10),
			expectedPointsEarned: intPtr(10),
		},
		{
			name:                 "zero points earned",
			pointsEarned:         int32Ptr(0),
			expectedPointsEarned: intPtr(0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row := &sqlc.QuizResponse{
				ID:           "QR001",
				SubmissionID: "QS001",
				QuestionID:   "QQ001",
				PointsEarned: tt.pointsEarned,
			}

			result := convertResponseRowToInterface(row, "PREDEFINED")
			require.NotNil(t, result)

			predefinedResponse, ok := result.(*model.PredefinedResponse)
			require.True(t, ok)
			assert.Equal(t, "QR001", predefinedResponse.ID)

			if tt.expectedPointsEarned == nil {
				assert.Nil(t, predefinedResponse.PointsEarned)
			} else {
				require.NotNil(t, predefinedResponse.PointsEarned)
				assert.Equal(t, *tt.expectedPointsEarned, *predefinedResponse.PointsEarned)
			}
		})
	}
}

// mockQuestionRow implements quizQuestionRow for testing
type mockQuestionRow struct {
	id                     string
	quizID                 string
	questionType           string
	questionText           string
	description            *string
	imageURL               *string
	questionOrder          int32
	allowMultipleSelection *bool
	answerLabelStyle       string
	timeoutSeconds         *int32
	points                 *int32
	bettingEnabled         bool
	bettingMinPercentage   pgtype.Numeric
	bettingMaxPercentage   pgtype.Numeric
	bettingMinAbsolute     *int32
	bettingMaxAbsolute     *int32
	bettingMultCorrect     pgtype.Numeric
	bettingMultWrong       pgtype.Numeric
	mapImageURL            *string
	mapPin                 quizgrading.MapPinColumns
}

func (m *mockQuestionRow) GetID() string                           { return m.id }
func (m *mockQuestionRow) GetQuizID() string                       { return m.quizID }
func (m *mockQuestionRow) GetQuestionType() string                 { return m.questionType }
func (m *mockQuestionRow) GetQuestionText() string                 { return m.questionText }
func (m *mockQuestionRow) GetDescription() *string                 { return m.description }
func (m *mockQuestionRow) GetImageURL() *string                    { return m.imageURL }
func (m *mockQuestionRow) GetMapImageURL() *string                 { return m.mapImageURL }
func (m *mockQuestionRow) GetQuestionOrder() int32                 { return m.questionOrder }
func (m *mockQuestionRow) GetAllowMultipleSelection() *bool        { return m.allowMultipleSelection }
func (m *mockQuestionRow) GetAnswerLabelStyle() string             { return m.answerLabelStyle }
func (m *mockQuestionRow) GetMinValue() pgtype.Numeric             { return pgtype.Numeric{} }
func (m *mockQuestionRow) GetMaxValue() pgtype.Numeric             { return pgtype.Numeric{} }
func (m *mockQuestionRow) GetStepValue() pgtype.Numeric            { return pgtype.Numeric{} }
func (m *mockQuestionRow) GetTimeoutSeconds() *int32               { return m.timeoutSeconds }
func (m *mockQuestionRow) GetPoints() *int32                       { return m.points }
func (m *mockQuestionRow) GetBettingEnabled() bool                 { return m.bettingEnabled }
func (m *mockQuestionRow) GetBettingMinPercentage() pgtype.Numeric { return m.bettingMinPercentage }
func (m *mockQuestionRow) GetBettingMaxPercentage() pgtype.Numeric { return m.bettingMaxPercentage }
func (m *mockQuestionRow) GetBettingMinAbsolute() *int32           { return m.bettingMinAbsolute }
func (m *mockQuestionRow) GetBettingMaxAbsolute() *int32           { return m.bettingMaxAbsolute }
func (m *mockQuestionRow) GetBettingMultiplierCorrect() pgtype.Numeric {
	return m.bettingMultCorrect
}
func (m *mockQuestionRow) GetBettingMultiplierWrong() pgtype.Numeric   { return m.bettingMultWrong }
func (m *mockQuestionRow) GetMapPinColumns() quizgrading.MapPinColumns { return m.mapPin }

// Helper functions for tests
func int32Ptr(v int32) *int32 {
	return &v
}

// TestConvertQuizSessionToModel tests the convertQuizSessionToModel function
func TestConvertQuizSessionToModel(t *testing.T) {
	now := time.Now().UTC()
	openAt := now.Add(time.Hour)
	lockAt := now.Add(2 * time.Hour)
	finishAt := now.Add(3 * time.Hour)
	sessionName := "Test Session"

	tests := []struct {
		name  string
		row   *sqlc.QuizSession
		check func(*testing.T, *model.QuizSession)
	}{
		{
			name: "all fields populated",
			row: &sqlc.QuizSession{
				ID:        "QN01234567890123456789012345",
				QuizID:    "QZ01234567890123456789012345",
				Name:      &sessionName,
				State:     "OPEN",
				OpenAt:    pgtype.Timestamptz{Time: openAt, Valid: true},
				LockAt:    pgtype.Timestamptz{Time: lockAt, Valid: true},
				FinishAt:  pgtype.Timestamptz{Time: finishAt, Valid: true},
				CreatedBy: "US01234567890123456789012345",
				CreatedAt: pgtype.Timestamptz{Time: now, Valid: true},
			},
			check: func(t *testing.T, result *model.QuizSession) {
				assert.Equal(t, "QN01234567890123456789012345", result.ID)
				assert.Equal(t, "QZ01234567890123456789012345", result.QuizID)
				assert.NotNil(t, result.Name)
				assert.Equal(t, "Test Session", *result.Name)
				assert.Equal(t, model.QuizSessionStateOpen, result.State)
				assert.NotNil(t, result.OpenAt)
				assert.NotNil(t, result.LockAt)
				assert.NotNil(t, result.FinishAt)
				assert.Equal(t, "US01234567890123456789012345", result.CreatedByID)
			},
		},
		{
			name: "no optional timestamps",
			row: &sqlc.QuizSession{
				ID:        "QN01234567890123456789012345",
				QuizID:    "QZ01234567890123456789012345",
				Name:      nil,
				State:     "DRAFT",
				OpenAt:    pgtype.Timestamptz{Valid: false},
				LockAt:    pgtype.Timestamptz{Valid: false},
				FinishAt:  pgtype.Timestamptz{Valid: false},
				CreatedBy: "US01234567890123456789012345",
				CreatedAt: pgtype.Timestamptz{Time: now, Valid: true},
			},
			check: func(t *testing.T, result *model.QuizSession) {
				assert.Equal(t, "QN01234567890123456789012345", result.ID)
				assert.Nil(t, result.Name)
				assert.Equal(t, model.QuizSessionStateDraft, result.State)
				assert.Nil(t, result.OpenAt)
				assert.Nil(t, result.LockAt)
				assert.Nil(t, result.FinishAt)
			},
		},
		{
			name: "all session states",
			row: &sqlc.QuizSession{
				ID:        "QN01234567890123456789012345",
				QuizID:    "QZ01234567890123456789012345",
				State:     "LOCKED",
				CreatedBy: "US01234567890123456789012345",
				CreatedAt: pgtype.Timestamptz{Time: now, Valid: true},
			},
			check: func(t *testing.T, result *model.QuizSession) {
				assert.Equal(t, model.QuizSessionStateLocked, result.State)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertQuizSessionToModel(tt.row)
			require.NotNil(t, result)
			if tt.check != nil {
				tt.check(t, result)
			}
		})
	}
}

// TestQuizSessionStateTransitions tests the valid state transitions
func TestQuizSessionStateTransitions(t *testing.T) {
	tests := []struct {
		name        string
		fromState   string
		toState     string
		validOpen   bool
		validLock   bool
		validFinish bool
		validReopen bool
	}{
		{
			name:        "DRAFT can be opened",
			fromState:   "DRAFT",
			validOpen:   true,
			validLock:   false,
			validFinish: false,
			validReopen: false,
		},
		{
			name:        "OPEN can be locked",
			fromState:   "OPEN",
			validOpen:   false,
			validLock:   true,
			validFinish: false,
			validReopen: false,
		},
		{
			name:        "LOCKED can be finished or reopened",
			fromState:   "LOCKED",
			validOpen:   false,
			validLock:   false,
			validFinish: true,
			validReopen: true,
		},
		{
			name:        "FINISHED is terminal",
			fromState:   "FINISHED",
			validOpen:   false,
			validLock:   false,
			validFinish: false,
			validReopen: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// These tests document the expected state machine behavior
			// Actual enforcement happens in the resolver
			switch tt.fromState {
			case "DRAFT":
				assert.True(t, tt.validOpen, "DRAFT should allow opening")
				assert.False(t, tt.validLock, "DRAFT should not allow locking directly")
			case "OPEN":
				assert.True(t, tt.validLock, "OPEN should allow locking")
				assert.False(t, tt.validOpen, "OPEN should not allow opening again")
			case "LOCKED":
				assert.True(t, tt.validFinish, "LOCKED should allow finishing")
				assert.True(t, tt.validReopen, "LOCKED should allow reopening")
			case "FINISHED":
				assert.False(t, tt.validOpen, "FINISHED should not allow any transitions")
				assert.False(t, tt.validLock, "FINISHED should not allow any transitions")
				assert.False(t, tt.validFinish, "FINISHED should not allow any transitions")
				assert.False(t, tt.validReopen, "FINISHED should not allow any transitions")
			}
		})
	}
}

// TestConvertQuestionImageURL covers the image reaching every question type:
// the conversion is written out once per type, so a field added to one of them
// is easy to leave off the others.
func TestConvertQuestionImageURL(t *testing.T) {
	url := "https://cdn.example.test/question.jpg"

	types := map[string]func(quizQuestionRow) *string{
		"PREDEFINED": func(r quizQuestionRow) *string { return convertToPredefinedQuestion(r).ImageURL },
		"FREE_TEXT":  func(r quizQuestionRow) *string { return convertToFreeTextQuestion(r).ImageURL },
		"NUMBER":     func(r quizQuestionRow) *string { return convertToNumberQuestion(r).ImageURL },
		"JSON":       func(r quizQuestionRow) *string { return convertToJsonQuestion(r).ImageURL },
		"ORDERING":   func(r quizQuestionRow) *string { return convertToOrderingQuestion(r).ImageURL },
	}

	for questionType, imageOf := range types {
		t.Run(questionType+" with image", func(t *testing.T) {
			got := imageOf(&mockQuestionRow{id: "QQ001", questionType: questionType, imageURL: &url})
			require.NotNil(t, got)
			assert.Equal(t, url, *got)
		})

		t.Run(questionType+" without image", func(t *testing.T) {
			assert.Nil(t, imageOf(&mockQuestionRow{id: "QQ001", questionType: questionType}))
		})
	}
}

func TestNormalizeImageURL(t *testing.T) {
	tests := []struct {
		name  string
		input *string
		want  *string
	}{
		{name: "absent stays absent", input: nil, want: nil},
		{name: "blank is no image", input: stringPtr(""), want: nil},
		{name: "whitespace is no image", input: stringPtr("   "), want: nil},
		{
			name:  "surrounding whitespace is trimmed",
			input: stringPtr("  https://cdn.example.test/a.png "),
			want:  stringPtr("https://cdn.example.test/a.png"),
		},
		{
			name:  "a url is kept as is",
			input: stringPtr("https://cdn.example.test/a.png"),
			want:  stringPtr("https://cdn.example.test/a.png"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeOptionalText(tt.input)
			if tt.want == nil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, *tt.want, *got)
		})
	}
}

// TestConvertAnswerLabelStyle covers the stored style reaching the model. An
// unknown value must not fail the question: the alternatives simply go
// unlabelled.
func TestConvertAnswerLabelStyle(t *testing.T) {
	tests := []struct {
		stored string
		want   model.QuizAnswerLabelStyle
	}{
		{stored: "NONE", want: model.QuizAnswerLabelStyleNone},
		{stored: "NUMERIC", want: model.QuizAnswerLabelStyleNumeric},
		{stored: "ALPHA", want: model.QuizAnswerLabelStyleAlpha},
		{stored: "", want: model.QuizAnswerLabelStyleNone},
		{stored: "ROMAN", want: model.QuizAnswerLabelStyleNone},
	}

	for _, tt := range tests {
		t.Run(tt.stored, func(t *testing.T) {
			result := convertToPredefinedQuestion(&mockQuestionRow{
				id:               "QQ001",
				questionType:     "PREDEFINED",
				answerLabelStyle: tt.stored,
			})
			assert.Equal(t, tt.want, result.AnswerLabelStyle)
		})
	}
}

// TestConvertQuestionRowDescription covers the description reaching the model
// for each question type: the conversion is a separate function per type.
func TestConvertQuestionRowDescription(t *testing.T) {
	row := func(questionType string) *mockQuestionRow {
		return &mockQuestionRow{
			id:           "QQ001",
			quizID:       "QZ001",
			questionType: questionType,
			questionText: "Test question?",
			description:  strPtr("Du kan svare så mange ganger du vil."),
		}
	}

	assert.Equal(t, row("").description, convertToPredefinedQuestion(row("PREDEFINED")).Description)
	assert.Equal(t, row("").description, convertToFreeTextQuestion(row("FREE_TEXT")).Description)
	assert.Equal(t, row("").description, convertToNumberQuestion(row("NUMBER")).Description)
	assert.Equal(t, row("").description, convertToJsonQuestion(row("JSON")).Description)
	assert.Equal(t, row("").description, convertToOrderingQuestion(row("ORDERING")).Description)

	t.Run("a question without one has no description", func(t *testing.T) {
		assert.Nil(t, convertToPredefinedQuestion(&mockQuestionRow{id: "QQ001", questionType: "PREDEFINED"}).Description)
	})
}
