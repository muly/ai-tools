package service

import "context"

// Answerer finds the best documentation answer for a question.
type Answerer interface {
	Answer(ctx context.Context, question string) (Answer, error)
}

var _ Answerer = (*QuestionService)(nil)
