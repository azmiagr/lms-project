package helper

import (
	"encoding/json"
	"fmt"
	"github.com/azmiagr/lms-project/model"
	"strings"
)

var questionPointsByDifficulty = map[string]int{
	"easy":   4,
	"medium": 4,
	"hard":   4,
}

func GetQuestionPoints(difficulty string) int {
	if points, exists := questionPointsByDifficulty[strings.ToLower(difficulty)]; exists {
		return points
	}

	return 4
}

func BuildAddQuestionRequestFromMultipart(form model.AddQuestionMultipartRequest) (*model.AddQuestionToQuizRequest, error) {
	req := &model.AddQuestionToQuizRequest{
		QuestionText: form.QuestionText,
		QuestionType: form.QuestionType,
		Difficulty:   form.Difficulty,
	}

	if form.Explanation != "" {
		req.Explanation = &form.Explanation
	}

	if form.OptionsJSON != "" {
		if err := json.Unmarshal([]byte(form.OptionsJSON), &req.Options); err != nil {
			return nil, err
		}
	}

	if form.MatchingPairsJSON != "" {
		if err := json.Unmarshal([]byte(form.MatchingPairsJSON), &req.MatchingPairs); err != nil {
			return nil, err
		}
	}

	if err := ValidateQuestionPayload(req.QuestionType, len(req.Options), len(req.MatchingPairs)); err != nil {
		return nil, err
	}

	return req, nil
}

func BuildUpdateQuestionRequestFromMultipart(form model.UpdateQuestionMultipartRequest) (*model.UpdateQuestionRequest, error) {
	req := &model.UpdateQuestionRequest{
		QuestionText: form.QuestionText,
		QuestionType: form.QuestionType,
		Difficulty:   form.Difficulty,
		Explanation:  form.Explanation,
	}

	if form.OptionsJSON != "" {
		if err := json.Unmarshal([]byte(form.OptionsJSON), &req.Options); err != nil {
			return nil, err
		}
	}

	if form.MatchingPairsJSON != "" {
		if err := json.Unmarshal([]byte(form.MatchingPairsJSON), &req.MatchingPairs); err != nil {
			return nil, err
		}
	}

	return req, nil
}

func ValidateQuestionPayload(questionType string, optionCount, matchingPairCount int) error {
	switch questionType {
	case "single", "multiple":
		if matchingPairCount > 0 {
			return fmt.Errorf("matching_pairs_json is only allowed for matching questions")
		}
		if optionCount == 0 {
			return fmt.Errorf("options_json is required for %s questions", questionType)
		}
	case "matching":
		if optionCount > 0 {
			return fmt.Errorf("options_json is only allowed for single or multiple questions")
		}
		if matchingPairCount == 0 {
			return fmt.Errorf("matching_pairs_json is required for matching questions")
		}
	}

	return nil
}
