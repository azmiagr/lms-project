package model

import (
	"time"

	"github.com/google/uuid"
)

type CreateContentRequest struct {
	Title string `json:"title" binding:"required"`
	Type  string `json:"type" binding:"required,oneof=materi quiz"`
}

type AddTextBlockRequest struct {
	TextContent string `json:"text_content" binding:"required"`
}

type AddMediaBlockRequest struct {
	MediaType  string `form:"media_type" binding:"required,oneof=image video youtube"`
	YoutubeURL string `form:"youtube_url"`
}

type AddQuizBlockRequest struct {
	Question      string                `json:"question" binding:"required"`
	QuestionType  string                `json:"question_type" binding:"required"`
	Difficulty    string                `json:"difficulty" binding:"required,oneof=easy medium hard"`
	Options       []QuizOptionRequest   `json:"options,omitempty"`
	MatchingPairs []MatchingPairRequest `json:"matching_pairs,omitempty"`
}

type QuizOptionRequest struct {
	Text      string `json:"text" binding:"required"`
	IsCorrect bool   `json:"is_correct"`
}

type ContentResponse struct {
	ContentID uuid.UUID `json:"content_id"`
	Title     string    `json:"title"`
}

type TextBlockResponse struct {
	BlockID     uuid.UUID `json:"block_id"`
	Type        string    `json:"type"`
	Sequence    int       `json:"sequence"`
	TextContent string    `json:"text_content"`
}

type MediaBlockResponse struct {
	BlockID   uuid.UUID `json:"block_id"`
	Type      string    `json:"type"`
	Sequence  int       `json:"sequence"`
	MediaType string    `json:"media_type"`
	MediaURL  string    `json:"media_url"`
}

type QuizBlockResponse struct {
	BlockID  uuid.UUID       `json:"block_id"`
	Type     string          `json:"type"`
	Sequence int             `json:"sequence"`
	Question *QuestionDetail `json:"question"`
}

type ContentParam struct {
	ContentID uuid.UUID `json:"-"`
}

type UpdateContentRequest struct {
	Title *string `json:"title"`
}
type UpdateContentResponse struct {
	ContentID uuid.UUID `json:"content_id"`
	Title     string    `json:"title"`
	Sequence  int       `json:"sequence"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ReorderBlocksRequest struct {
	BlockOrders []BlockOrder `json:"block_orders" binding:"required,min=1"`
}
type BlockOrder struct {
	BlockID  uuid.UUID `json:"block_id" binding:"required"`
	Sequence int       `json:"sequence" binding:"required,min=1"`
}

type ReorderBlocksResponse struct {
	ContentID     uuid.UUID `json:"content_id"`
	BlocksUpdated int       `json:"blocks_updated"`
}

type ReorderContentsRequest struct {
	ContentOrders []ContentOrder `json:"content_orders" binding:"required,min=1"`
}

type ContentOrder struct {
	ContentID uuid.UUID `json:"content_id" binding:"required"`
	Sequence  int       `json:"sequence" binding:"required,min=1"`
}

type ReorderContentsResponse struct {
	TopicID         uuid.UUID `json:"topic_id"`
	ContentsUpdated int       `json:"contents_updated"`
}

type UpdateTextBlockRequest struct {
	TextContent string `json:"text_content" binding:"required"`
}

type UpdateTextBlockResponse struct {
	BlockID     uuid.UUID `json:"block_id"`
	Type        string    `json:"type"`
	TextContent string    `json:"text_content"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UpdateMediaBlockRequest struct {
	MediaType  string `form:"media_type" binding:"required,oneof=image video youtube"`
	YoutubeURL string `form:"youtube_url"`
}

type UpdateMediaBlockResponse struct {
	BlockID   uuid.UUID `json:"block_id"`
	Type      string    `json:"type"`
	MediaType string    `json:"media_type"`
	MediaURL  string    `json:"media_url"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateQuizBlockRequest struct {
	Question     string              `json:"question" binding:"required"`
	QuestionType string              `json:"question_type" binding:"required"`
	Points       int                 `json:"points" binding:"required"`
	Options      []QuizOptionRequest `json:"options" binding:"required,min=2"`
}

type UpdateQuizBlockResponse struct {
	BlockID    uuid.UUID `json:"block_id"`
	Type       string    `json:"type"`
	QuestionID uuid.UUID `json:"question_id"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type GetContentBlock struct {
	ContentBlockID uuid.UUID `json:"-"`
}

type GetContentDetailsResponse struct {
	ContentID   uuid.UUID     `json:"content_id"`
	Title       string        `json:"title"`
	Type        string        `json:"type"`
	Sequence    int           `json:"sequence"`
	TopicID     uuid.UUID     `json:"topic_id"`
	TopicName   string        `json:"topic_name"`
	IsCompleted bool          `json:"is_completed"`
	Blocks      []BlockDetail `json:"blocks"`
}
type BlockDetail struct {
	BlockID     uuid.UUID        `json:"block_id"`
	Type        string           `json:"type"`
	Sequence    int              `json:"sequence"`
	TextContent string           `json:"text_content,omitempty"`
	MediaType   string           `json:"media_type,omitempty"`
	MediaURL    string           `json:"media_url,omitempty"`
	Questions   []QuestionDetail `json:"questions,omitempty"`
}
type QuestionDetail struct {
	QuestionID    uuid.UUID             `json:"question_id"`
	QuestionText  string                `json:"question_text"`
	QuestionType  string                `json:"question_type"`
	Points        int                   `json:"points"`
	Options       []OptionDetail        `json:"options,omitempty"`
	MatchingPairs []MatchingPairDetails `json:"matching_pairs,omitempty"`
}
type MatchingPairDetails struct {
	PairID        uuid.UUID `json:"pair_id"`
	LeftText      string    `json:"left_text"`
	RightText     string    `json:"right_text"`
	LeftOptionID  uuid.UUID `json:"left_option_id,omitempty"`
	RightOptionID uuid.UUID `json:"right_option_id,omitempty"`
}

type OptionDetail struct {
	OptionID   uuid.UUID `json:"option_id"`
	OptionText string    `json:"option_text"`
	Sequence   int       `json:"sequence"`
}

type AddQuestionRequest struct {
	QuestionText  string                `json:"question_text" binding:"required"`
	QuestionType  string                `json:"question_type" binding:"required,oneof=single multiple matching"`
	Difficulty    string                `json:"difficulty" binding:"required,oneof=easy medium hard"`
	Options       []QuizOptionRequest   `json:"options,omitempty"`
	MatchingPairs []MatchingPairRequest `json:"matching_pairs,omitempty"`
}

type AddQuestionResponse struct {
	QuestionID    uuid.UUID             `json:"question_id"`
	QuestionText  string                `json:"question_text"`
	QuestionType  string                `json:"question_type"`
	Difficulty    string                `json:"difficulty"`
	Points        int                   `json:"points"`
	Options       []OptionDetail        `json:"options,omitempty"`
	MatchingPairs []MatchingPairDetails `json:"matching_pairs,omitempty"`
}

type MarkCompleteResponse struct {
	ContentID   uuid.UUID  `json:"content_id"`
	IsCompleted bool       `json:"is_completed"`
	CompletedAt *time.Time `json:"completed_at"`
	ExpGained   int        `json:"exp_gained"`
	TotalExp    int        `json:"total_exp"`
}

type GetQuizDetailsResponse struct {
	ContentID   uuid.UUID      `json:"content_id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Settings    QuizSettings   `json:"settings"`
	Questions   []QuizQuestion `json:"questions"`
}

type QuizSettings struct {
	TimeLimit       int `json:"time_limit"`
	PassingScore    int `json:"passing_score"`
	QuestionsToShow int `json:"questions_to_show"`
}

type QuizQuestion struct {
	QuestionID   uuid.UUID        `json:"question_id"`
	Text         string           `json:"text"`
	Type         string           `json:"type"`
	Points       int              `json:"points"`
	Difficulty   string           `json:"difficulty"`
	Options      []QuizOption     `json:"options,omitempty"`
	LeftOptions  []MatchingOption `json:"left_options,omitempty"`
	RightOptions []MatchingOption `json:"right_options,omitempty"`
}

type QuizOption struct {
	OptionID  uuid.UUID `json:"option_id"`
	Text      string    `json:"text"`
	IsCorrect bool      `json:"is_correct"`
}

type CheckAnswerRequest struct {
	QuestionID        uuid.UUID            `json:"question_id" binding:"required"`
	SelectedOptionID  *uuid.UUID           `json:"selected_option_id"`
	SelectedOptionIDs []uuid.UUID          `json:"selected_option_ids"`
	MatchingPairs     []MatchingPairAnswer `json:"matching_pairs"`
}

type CheckAnswerResponse struct {
	QuestionID       uuid.UUID             `json:"question_id"`
	IsCorrect        bool                  `json:"is_correct"`
	CorrectOptionID  *uuid.UUID            `json:"correct_option_id,omitempty"`
	CorrectOptionIDs []uuid.UUID           `json:"correct_option_ids,omitempty"`
	CorrectPairs     []MatchingPairRequest `json:"correct_pairs,omitempty"`
	Explanation      string                `json:"explanation,omitempty"`
}

type ResumeQuizResponse struct {
	AttemptID     uuid.UUID                `json:"attempt_id"`
	ContentID     uuid.UUID                `json:"content_id"`
	Title         string                   `json:"title"`
	StartedAt     time.Time                `json:"started_at"`
	TimeLimit     *int                     `json:"time_limit_minutes,omitempty"`
	TimeRemaining *int                     `json:"time_remaining_minutes,omitempty"`
	Questions     []QuizQuestionWithAnswer `json:"questions"`
}

type QuizQuestionWithAnswer struct {
	QuestionID   uuid.UUID        `json:"question_id"`
	QuestionText string           `json:"question_text"`
	QuestionType string           `json:"question_type"`
	Points       int              `json:"points"`
	Sequence     int              `json:"sequence"`
	Options      []OptionDetail   `json:"options,omitempty"`
	LeftOptions  []MatchingOption `json:"left_options,omitempty"`
	RightOptions []MatchingOption `json:"right_options,omitempty"`
	SavedAnswer  []uuid.UUID      `json:"saved_answer,omitempty"`
	IsAnswered   bool             `json:"is_answered"`
}

type QuizQuestionDetail struct {
	QuestionID   uuid.UUID      `json:"question_id"`
	QuestionText string         `json:"question_text"`
	QuestionType string         `json:"question_type"`
	Points       int            `json:"points"`
	Sequence     int            `json:"sequence"`
	Options      []OptionDetail `json:"options"`
}

type QuizAnswerDetail struct {
	QuestionID        uuid.UUID             `json:"question_id"`
	SelectedOptionID  *uuid.UUID            `json:"selected_option_id,omitempty"`
	SelectedOptionIDs []uuid.UUID           `json:"selected_option_ids,omitempty"`
	MatchingPairs     []MatchingPairRequest `json:"matching_pairs,omitempty"`
}

type GetContentDetailsTeacherResponse struct {
	ContentID   uuid.UUID                `json:"content_id"`
	Title       string                   `json:"title"`
	Description string                   `json:"description"`
	Type        string                   `json:"type"`
	Blocks      []ContentBlockTeacher    `json:"blocks"`
	QuizConfig  *QuizConfigurationDetail `json:"quiz_config,omitempty"`
}
type ContentBlockTeacher struct {
	BlockID     uuid.UUID               `json:"block_id"`
	Type        string                  `json:"type"`
	Order       int                     `json:"order"`
	TextContent *string                 `json:"text_content,omitempty"`
	MediaURL    *string                 `json:"media_url,omitempty"`
	MediaType   *string                 `json:"media_type,omitempty"`
	Questions   []QuestionDetailTeacher `json:"questions,omitempty"`
}
type QuestionDetailTeacher struct {
	QuestionID    uuid.UUID             `json:"question_id"`
	QuestionText  string                `json:"question_text"`
	QuestionType  string                `json:"question_type"`
	Points        int                   `json:"points"`
	Explanation   *string               `json:"explanation,omitempty"`
	Options       []OptionDetailTeacher `json:"options,omitempty"`
	MatchingPairs []MatchingPairDetails `json:"matching_pairs,omitempty"`
}
type OptionDetailTeacher struct {
	OptionID   uuid.UUID `json:"option_id"`
	OptionText string    `json:"option_text"`
	IsCorrect  bool      `json:"is_correct"`
}
type QuizConfigurationDetail struct {
	PassingScore float64 `json:"passing_score"`
	TimeLimit    *int    `json:"time_limit,omitempty"`
}
