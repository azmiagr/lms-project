package helper

import (
	"encoding/json"
	"stuudi/model"
)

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
