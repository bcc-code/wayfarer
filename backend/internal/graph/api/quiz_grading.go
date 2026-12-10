package api

import (
	"context"
	"fmt"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/graph/api/model"
	"github.com/bcc-media/wayfarer/internal/loaders"
	"github.com/bcc-media/wayfarer/internal/services/quizgrading"
)

// gradeQuizResponse grades a response, loading the question's answers
// (Ristretto-cached static data) only for question types that are graded.
// Returns nil when the response is not graded, and a field error when a
// PREDEFINED selection can't be stored.
func gradeQuizResponse(ctx context.Context, l *loaders.Loaders, q scoredQuestion, response quizgrading.Response) (*bool, error) {
	if !quizgrading.IsGradable(q.Type) {
		return nil, nil
	}

	loaded, err := l.QuizAnswersByQuestionLoader.Load(ctx, q.ID)()
	if err != nil {
		return nil, fmt.Errorf("failed to load answers: %w", err)
	}
	answers := toGradingAnswers(loaded)

	if q.Type == quizgrading.QuestionTypePredefined && response.SelectedAnswerIDs != nil {
		if err := quizgrading.CheckSelection(response.SelectedAnswerIDs, answers, q.AllowMultipleSelection); err != nil {
			return nil, fieldError("selectedAnswerIds", err.Error())
		}
	}

	return quizgrading.Grade(q.Type, response, answers), nil
}

// toGradingAnswers converts loaded answers, keeping their answer_order.
func toGradingAnswers(answers []*model.QuizPredefinedAnswer) []quizgrading.Answer {
	result := make([]quizgrading.Answer, len(answers))
	for i, a := range answers {
		result[i] = quizgrading.Answer{ID: a.ID, IsCorrect: a.IsCorrectValue}
	}
	return result
}

// scoredQuestion is what scoring a response needs to know about its question.
type scoredQuestion struct {
	Type                   string
	ID                     string
	Points                 *int
	AllowMultipleSelection bool                     // PREDEFINED only
	MapPin                 quizgrading.MapPinConfig // MAP_PIN only
}

func scoredQuestionFromModel(q model.QuizQuestion) scoredQuestion {
	s := scoredQuestion{Type: quizQuestionTypeString(q), ID: q.GetID(), Points: q.GetPoints()}
	switch q := q.(type) {
	case *model.PredefinedQuestion:
		s.AllowMultipleSelection = q.AllowMultipleSelection
	case *model.MapPinQuestion:
		s.MapPin = q.MapPin
	}
	return s
}

func scoredQuestionFromRow(q *sqlc.GetQuizQuestionByIDRow) (scoredQuestion, error) {
	s := scoredQuestion{Type: q.QuestionType, ID: q.ID}
	if q.AllowMultipleSelection != nil {
		s.AllowMultipleSelection = *q.AllowMultipleSelection
	}
	if q.Points != nil {
		points := int(*q.Points)
		s.Points = &points
	}
	if q.QuestionType == "MAP_PIN" {
		mapPin, err := getQuizQuestionByIDRowAdapter{q}.GetMapPinColumns().Config()
		if err != nil {
			return s, fmt.Errorf("failed to read map config: %w", err)
		}
		s.MapPin = mapPin
	}
	return s, nil
}

// scoreQuizResponse returns a response's verdict and the points it earned (nil
// for none). MAP_PIN is scored by MapPinScore and never graded; it must be
// handled before gradeQuizResponse, whose IsGradable check would leave it at 0.
// Every other type earns the question's points when graded correct.
func scoreQuizResponse(ctx context.Context, l *loaders.Loaders, q scoredQuestion, response quizgrading.Response) (*bool, *int32, error) {
	if q.Type == "MAP_PIN" {
		if response.MapPosition == nil {
			return nil, nil, fieldError("mapPosition", "is required for MAP_PIN questions")
		}
		maxPoints := 0
		if q.Points != nil {
			maxPoints = *q.Points
		}
		points, _, err := quizgrading.MapPinScore(q.MapPin, maxPoints, *response.MapPosition)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to score map pin: %w", err)
		}
		p := int32(points)
		return nil, &p, nil
	}

	isCorrect, err := gradeQuizResponse(ctx, l, q, response)
	if err != nil {
		return nil, nil, err
	}
	if isCorrect != nil && *isCorrect && q.Points != nil {
		p := int32(*q.Points)
		return isCorrect, &p, nil
	}
	return isCorrect, nil, nil
}
