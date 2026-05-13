package helper

import (
	"strconv"

	apperrors "github.com/azmiagr/lms-project/pkg/errors"
)

func ParseLeaderboardLimit(raw string) (int, error) {
	if raw == "" {
		return 30, nil
	}

	limit, err := strconv.Atoi(raw)
	if err != nil {
		return 0, apperrors.BadRequest("limit must be a valid integer")
	}

	if limit < 0 {
		return 0, apperrors.BadRequest("limit must be greater than or equal to 0")
	}

	return limit, nil
}
