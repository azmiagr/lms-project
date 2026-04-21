package model

import (
	"time"

	"github.com/google/uuid"
)

type ConfigureQuizRequest struct {
	QuestionsToShow   int     `json:"questions_to_show" binding:"required,min=1"`
	IsRandomOrder     bool    `json:"is_random_order"`
	IsRandomSelection bool    `json:"is_random_selection"`
	PassingScore      float64 `json:"passing_score" binding:"required,min=0,max=100"`
	TimeLimitMinutes  *int    `json:"time_limit_minutes" binding:"omitempty,min=1"`
}

type QuizConfigurationResponse struct {
	ConfigID             uuid.UUID `json:"config_id"`
	ContentID            uuid.UUID `json:"content_id"`
	TotalQuestionsInBank int       `json:"total_questions_in_bank"`
	QuestionsToShow      int       `json:"questions_to_show"`
	IsRandomOrder        bool      `json:"is_random_order"`
	IsRandomSelection    bool      `json:"is_random_selection"`
	PassingScore         float64   `json:"passing_score"`
	TimeLimitMinutes     *int      `json:"time_limit_minutes"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type ConfigParam struct {
	ContentID uuid.UUID `json:"-"`
}

type AddQuestionToQuizRequest struct {
	QuestionText  string                `json:"question_text" binding:"required"`
	QuestionType  string                `json:"question_type" binding:"required,oneof=single multiple matching"`
	Difficulty    string                `json:"difficulty" binding:"required,oneof=easy medium hard"`
	Explanation   *string               `json:"explanation"`
	ImageURL      *string               `json:"image_url"`
	Options       []QuizOptionRequest   `json:"options,omitempty"`
	MatchingPairs []MatchingPairRequest `json:"matching_pairs,omitempty"`
}

type AddQuestionMultipartRequest struct {
	QuestionText      string `form:"question_text" binding:"required"`
	QuestionType      string `form:"question_type" binding:"required,oneof=single multiple matching"`
	Difficulty        string `form:"difficulty" binding:"required,oneof=easy medium hard"`
	Explanation       string `form:"explanation"`
	OptionsJSON       string `form:"options_json"`
	MatchingPairsJSON string `form:"matching_pairs_json"`
}

type AddQuestionToQuizResponse struct {
	QuestionID    uuid.UUID             `json:"question_id"`
	QuestionText  string                `json:"question_text"`
	QuestionType  string                `json:"question_type"`
	Difficulty    string                `json:"difficulty"`
	Points        int                   `json:"points"`
	Explanation   *string               `json:"explanation"`
	ImageURL      *string               `json:"image_url"`
	Sequence      int                   `json:"sequence"`
	Options       []OptionDetail        `json:"options,omitempty"`
	MatchingPairs []MatchingPairDetails `json:"matching_pairs,omitempty"`
}

type MatchingPairRequest struct {
	LeftText  string `json:"left_text" binding:"required"`
	RightText string `json:"right_text" binding:"required"`
}

type UpdateQuestionRequest struct {
	QuestionText  *string               `json:"question_text"`
	QuestionType  *string               `json:"question_type" binding:"omitempty,oneof=single multiple matching"`
	Difficulty    *string               `json:"difficulty" binding:"omitempty,oneof=easy medium hard"`
	Explanation   *string               `json:"explanation"`
	ImageURL      *string               `json:"image_url"`
	Options       []QuizOptionRequest   `json:"options"`
	MatchingPairs []MatchingPairRequest `json:"matching_pairs"`
}

type UpdateQuestionMultipartRequest struct {
	QuestionText      *string `form:"question_text"`
	QuestionType      *string `form:"question_type" binding:"omitempty,oneof=single multiple matching"`
	Difficulty        *string `form:"difficulty" binding:"omitempty,oneof=easy medium hard"`
	Explanation       *string `form:"explanation"`
	OptionsJSON       string  `form:"options_json"`
	MatchingPairsJSON string  `form:"matching_pairs_json"`
	RemoveImage       bool    `form:"remove_image"`
}

type QuizResultResponse struct {
	ContentID     uuid.UUID              `json:"content_id"`
	ContentTitle  string                 `json:"content_title"`
	TotalAttempts int                    `json:"total_attempts"`
	AverageScore  float64                `json:"average_score"`
	PassRate      float64                `json:"pass_rate"`
	Attempts      []StudentAttemptDetail `json:"attempts"`
}

type StudentAttemptDetail struct {
	AttemptID      uuid.UUID  `json:"attempt_id"`
	StudentID      uuid.UUID  `json:"student_id"`
	StudentName    string     `json:"student_name"`
	StudentEmail   string     `json:"student_email"`
	Score          *float64   `json:"score"`
	TotalQuestions int        `json:"total_questions"`
	CorrectAnswers int        `json:"correct_answers"`
	Percentage     float64    `json:"percentage"`
	StartedAt      time.Time  `json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at"`
}

type StartQuizResponse struct {
	AttemptID      uuid.UUID         `json:"attempt_id"`
	ContentID      uuid.UUID         `json:"content_id"`
	ContentTitle   string            `json:"content_title"`
	TotalQuestions int               `json:"total_questions"`
	TimeLimitMins  *int              `json:"time_limit_minutes"`
	PassingScore   float64           `json:"passing_score"`
	StartedAt      time.Time         `json:"started_at"`
	Questions      []QuestionForQuiz `json:"questions"`
}

type QuestionForQuiz struct {
	QuestionID   uuid.UUID        `json:"question_id"`
	QuestionText string           `json:"question_text"`
	QuestionType string           `json:"question_type"`
	Difficulty   string           `json:"difficulty"`
	Points       int              `json:"points"`
	ImageURL     *string          `json:"image_url"`
	Sequence     int              `json:"sequence"`
	Options      []OptionForQuiz  `json:"options,omitempty"`
	LeftOptions  []MatchingOption `json:"left_options,omitempty"`
	RightOptions []MatchingOption `json:"right_options,omitempty"`
}

type OptionForQuiz struct {
	OptionID   uuid.UUID `json:"option_id"`
	OptionText string    `json:"option_text"`
	Sequence   int       `json:"sequence"`
}

type MatchingOption struct {
	OptionID   uuid.UUID `json:"option_id"`
	OptionText string    `json:"option_text"`
}

type SubmitAnswerRequest struct {
	QuestionID        uuid.UUID            `json:"question_id" binding:"required"`
	SelectedOptionID  *uuid.UUID           `json:"selected_option_id,omitempty"`
	SelectedOptionIDs []uuid.UUID          `json:"selected_option_ids,omitempty"`
	MatchingPairs     []MatchingPairAnswer `json:"matching_pairs,omitempty"`
}

type MatchingPairAnswer struct {
	LeftOptionID  uuid.UUID `json:"left_option_id" binding:"required"`
	RightOptionID uuid.UUID `json:"right_option_id" binding:"required"`
}

type SubmitAnswerResponse struct {
	AnswerID     uuid.UUID `json:"answer_id"`
	QuestionID   uuid.UUID `json:"question_id"`
	IsCorrect    bool      `json:"is_correct"`
	PointsEarned int       `json:"points_earned"`
	MaxPoints    int       `json:"max_points"`

	ShowFeedback  bool    `json:"show_feedback,omitempty"`
	CorrectAnswer *string `json:"correct_answer,omitempty"`
}

type SubmitQuizResponse struct {
	AttemptID       uuid.UUID        `json:"attempt_id"`
	ContentID       uuid.UUID        `json:"content_id"`
	ContentTitle    string           `json:"content_title"`
	Score           float64          `json:"score"`
	MaxScore        int              `json:"max_score"`
	PassingScore    float64          `json:"passing_score"`
	Status          string           `json:"status"`
	TotalQuestions  int              `json:"total_questions"`
	CorrectAnswers  int              `json:"correct_answers"`
	FinishedAt      time.Time        `json:"finished_at"`
	TimeTaken       string           `json:"time_taken"`
	TotalExp        int              `json:"total_exp"`
	ExpGained       int              `json:"exp_gained"`
	QuestionResults []QuestionResult `json:"question_results,omitempty"`
}

type QuestionResult struct {
	QuestionID    uuid.UUID `json:"question_id"`
	QuestionText  string    `json:"question_text"`
	QuestionType  string    `json:"question_type"`
	IsCorrect     bool      `json:"is_correct"`
	PointsEarned  int       `json:"points_earned"`
	MaxPoints     int       `json:"max_points"`
	YourAnswer    *string   `json:"your_answer,omitempty"`
	CorrectAnswer *string   `json:"correct_answer,omitempty"`
	Explanation   *string   `json:"explanation,omitempty"`
}

type ViewQuizResultResponse struct {
	AttemptID         uuid.UUID        `json:"attempt_id"`
	ContentID         uuid.UUID        `json:"content_id"`
	ContentTitle      string           `json:"content_title"`
	Score             float64          `json:"score"`
	PassingScore      float64          `json:"passing_score"`
	Status            string           `json:"status"`
	CorrectAnswers    int              `json:"correct_answers"`
	TotalQuestions    int              `json:"total_questions"`
	AverageAnswerTime string           `json:"average_answer_time"`
	ExpGained         int              `json:"exp_gained"`
	TotalExp          int              `json:"total_exp"`
	StartedAt         time.Time        `json:"started_at"`
	FinishedAt        time.Time        `json:"finished_at"`
	TimeTaken         string           `json:"time_taken"`
	QuestionResults   []QuestionResult `json:"question_results,omitempty"`
}

type GetMyQuizAttemptsResponse struct {
	AttemptID            uuid.UUID  `json:"attempt_id"`
	ContentID            uuid.UUID  `json:"content_id"`
	ContentTitle         string     `json:"content_title"`
	CourseID             uuid.UUID  `json:"course_id"`
	CourseName           string     `json:"course_name"`
	TopicID              uuid.UUID  `json:"topic_id"`
	TopicName            string     `json:"topic_name"`
	Status               string     `json:"status"`
	StartedAt            time.Time  `json:"started_at"`
	SubmittedAt          *time.Time `json:"submitted_at,omitempty"`
	Score                *float64   `json:"score,omitempty"`
	TimeLimitMinutes     *int       `json:"time_limit_minutes,omitempty"`
	TimeElapsedMinutes   int        `json:"time_elapsed_minutes"`
	TimeRemainingMinutes *int       `json:"time_remaining_minutes,omitempty"`
	TotalQuestions       int        `json:"total_questions"`
	AnsweredQuestions    int        `json:"answered_questions"`
	CorrectAnswers       int        `json:"correct_answers"`
	ProgressPercentage   float64    `json:"progress_percentage"`
}

type ClearAnswerResponse struct {
	AttemptID  uuid.UUID `json:"attempt_id"`
	QuestionID uuid.UUID `json:"question_id"`
	IsAnswered bool      `json:"is_answered"`
}
