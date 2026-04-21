package model

import (
	"time"

	"github.com/google/uuid"
)

type CreateExamRequest struct {
	Title             string     `json:"title" binding:"required,min=3,max=255"`
	Description       *string    `json:"description"`
	Duration          int        `json:"duration" binding:"required,min=1"`
	PassingScore      float64    `json:"passing_score" binding:"required,min=0,max=100"`
	StartTime         *time.Time `json:"start_time"`
	EndTime           *time.Time `json:"end_time"`
	MaxAttempts       *int       `json:"max_attempts" binding:"omitempty,min=1"`
	QuestionsToShow   int        `json:"questions_to_show" binding:"required"`
	IsRandomOrder     bool       `json:"is_random_order"`
	IsRandomSelection bool       `json:"is_random_selection"`
}

type ExamResponse struct {
	ExamID               uuid.UUID  `json:"exam_id"`
	CourseID             uuid.UUID  `json:"course_id"`
	Title                string     `json:"title"`
	Description          *string    `json:"description"`
	ExamCode             string     `json:"exam_code"`
	Duration             int        `json:"duration"`
	PassingScore         float64    `json:"passing_score"`
	StartTime            *time.Time `json:"start_time"`
	EndTime              *time.Time `json:"end_time"`
	MaxAttempts          int        `json:"max_attempts"`
	TotalQuestionsInBank int        `json:"total_questions_in_bank"`
	QuestionsToShow      int        `json:"questions_to_show"`
	IsRandomOrder        bool       `json:"is_random_order"`
	IsRandomSelection    bool       `json:"is_random_selection"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

type ExamParam struct {
	CourseID uuid.UUID `json:"-"`
	ExamID   uuid.UUID `json:"-"`
	ExamCode string    `json:"-"`
}

type GetCourseExamResponse struct {
	ExamID      uuid.UUID `json:"exam_id"`
	ExamName    string    `json:"exam_name"`
	Description *string   `json:"description"`
}

type UpdateExamRequest struct {
	Title             *string    `json:"title" binding:"omitempty,min=3,max=255"`
	Description       *string    `json:"description"`
	Duration          *int       `json:"duration" binding:"omitempty,min=1"`
	PassingScore      *float64   `json:"passing_score" binding:"omitempty,min=0,max=100"`
	StartTime         *time.Time `json:"start_time"`
	EndTime           *time.Time `json:"end_time"`
	MaxAttempts       *int       `json:"max_attempts" binding:"omitempty,min=1"`
	QuestionsToShow   *int       `json:"questions_to_show"`
	IsRandomOrder     *bool      `json:"is_random_order"`
	IsRandomSelection *bool      `json:"is_random_selection"`
}

type ViewExamResultsResponse struct {
	ExamID       uuid.UUID            `json:"exam_id"`
	ExamTitle    string               `json:"exam_title"`
	PassingScore float64              `json:"passing_score"`
	Statistics   ExamStatistics       `json:"statistics"`
	Attempts     []StudentExamAttempt `json:"attempts"`
}
type ExamStatistics struct {
	TotalAttempts  int     `json:"total_attempts"`
	TotalStudents  int     `json:"total_students"`
	AverageScore   float64 `json:"average_score"`
	HighestScore   float64 `json:"highest_score"`
	LowestScore    float64 `json:"lowest_score"`
	PassRate       float64 `json:"pass_rate"`
	PassedStudents int     `json:"passed_students"`
	FailedStudents int     `json:"failed_students"`
}
type StudentExamAttempt struct {
	StudentID    uuid.UUID  `json:"student_id"`
	StudentName  string     `json:"student_name"`
	StudentEmail string     `json:"student_email"`
	TeamName     *string    `json:"team_name"`
	AttemptID    uuid.UUID  `json:"attempt_id"`
	Score        *float64   `json:"score"`
	Status       string     `json:"status"`
	AttemptCount int        `json:"attempt_count"`
	StartedAt    time.Time  `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
}

type AccessExamRequest struct {
	ExamCode string `json:"exam_code" binding:"required,len=6"`
}

type AccessExamResponse struct {
	ExamID         uuid.UUID  `json:"exam_id"`
	CourseID       uuid.UUID  `json:"course_id"`
	CourseName     string     `json:"course_name"`
	Title          string     `json:"title"`
	Description    *string    `json:"description"`
	Duration       int        `json:"duration"`
	PassingScore   float64    `json:"passing_score"`
	TotalQuestions int        `json:"total_questions"`
	StartTime      *time.Time `json:"start_time"`
	EndTime        *time.Time `json:"end_time"`
	MaxAttempts    int        `json:"max_attempts"`
	AttemptsUsed   int        `json:"attempts_used"`
	AttemptsLeft   int        `json:"attempts_left"`
	CanStart       bool       `json:"can_start"`
	Message        string     `json:"message"`
}

type StartExamResponse struct {
	AttemptID uuid.UUID          `json:"attempt_id"`
	ExamID    uuid.UUID          `json:"exam_id"`
	Title     string             `json:"title"`
	Duration  int                `json:"duration"`
	StartedAt time.Time          `json:"started_at"`
	EndsAt    time.Time          `json:"ends_at"`
	Questions []ExamQuestionView `json:"questions"`
	LivesInfo LivesInfo          `json:"lives_info"`
}
type ExamQuestionView struct {
	QuestionID   uuid.UUID        `json:"question_id"`
	QuestionText string           `json:"question_text"`
	QuestionType string           `json:"question_type"`
	Points       int              `json:"points"`
	ImageURL     *string          `json:"image_url"`
	Sequence     int              `json:"sequence"`
	Options      []ExamOptionView `json:"options"`
}
type ExamOptionView struct {
	OptionID     uuid.UUID  `json:"option_id"`
	OptionText   string     `json:"option_text"`
	Side         *string    `json:"side"`
	MatchingPair *uuid.UUID `json:"matching_pair"`
	Sequence     int        `json:"sequence"`
}

type SubmitExamAnswerRequest struct {
	QuestionID       uuid.UUID   `json:"question_id" binding:"required"`
	SelectedOptionID []uuid.UUID `json:"selected_option_id"`
}

type SubmitExamAnswerResponse struct {
	AnswerID   uuid.UUID `json:"answer_id"`
	QuestionID uuid.UUID `json:"question_id"`
	Saved      bool      `json:"saved"`
	Message    string    `json:"message"`
}

type ResumeExamResponse struct {
	AttemptID     uuid.UUID                `json:"attempt_id"`
	ExamID        uuid.UUID                `json:"exam_id"`
	Title         string                   `json:"title"`
	Duration      int                      `json:"duration"`
	StartedAt     time.Time                `json:"started_at"`
	EndsAt        time.Time                `json:"ends_at"`
	TimeRemaining int                      `json:"time_remaining"`
	Questions     []ExamQuestionWithAnswer `json:"questions"`
	LivesInfo     LivesInfo                `json:"lives_info"`
}
type ExamQuestionWithAnswer struct {
	QuestionID   uuid.UUID        `json:"question_id"`
	QuestionText string           `json:"question_text"`
	QuestionType string           `json:"question_type"`
	Points       int              `json:"points"`
	ImageURL     *string          `json:"image_url"`
	Sequence     int              `json:"sequence"`
	Options      []ExamOptionView `json:"options,omitempty"`
	LeftOptions  []MatchingOption `json:"left_options,omitempty"`
	RightOptions []MatchingOption `json:"right_options,omitempty"`
	SavedAnswer  []uuid.UUID      `json:"saved_answer"`
	IsAnswered   bool             `json:"is_answered"`
}

type SubmitExamFinalResponse struct {
	AttemptID       uuid.UUID            `json:"attempt_id"`
	ExamID          uuid.UUID            `json:"exam_id"`
	Score           float64              `json:"score"`
	TotalPoints     int                  `json:"total_points"`
	PassingScore    float64              `json:"passing_score"`
	Status          string               `json:"status"`
	SubmittedAt     time.Time            `json:"submitted_at"`
	QuestionResults []ExamQuestionResult `json:"question_results"`
}

type ExamQuestionResult struct {
	QuestionID   uuid.UUID `json:"question_id"`
	QuestionText string    `json:"question_text"`
	QuestionType string    `json:"question_type"`
	Points       int       `json:"points"`
	ImageURL     *string   `json:"image_url"`
	IsCorrect    bool      `json:"is_correct"`
	PointsEarned float64   `json:"points_earned"`
}

type ViewExamResultResponse struct {
	AttemptID       uuid.UUID                  `json:"attempt_id"`
	ExamID          uuid.UUID                  `json:"exam_id"`
	ExamTitle       string                     `json:"exam_title"`
	Score           float64                    `json:"score"`
	TotalPoints     int                        `json:"total_points"`
	EarnedPoints    float64                    `json:"earned_points"`
	PassingScore    float64                    `json:"passing_score"`
	Status          string                     `json:"status"`
	StartedAt       time.Time                  `json:"started_at"`
	SubmittedAt     time.Time                  `json:"submitted_at"`
	Duration        int                        `json:"duration"`
	QuestionDetails []ExamQuestionDetailResult `json:"question_details"`
}

type ExamQuestionDetailResult struct {
	QuestionID    uuid.UUID              `json:"question_id"`
	QuestionText  string                 `json:"question_text"`
	QuestionType  string                 `json:"question_type"`
	Points        int                    `json:"points"`
	ImageURL      *string                `json:"image_url"`
	PointsEarned  float64                `json:"points_earned"`
	IsCorrect     bool                   `json:"is_correct"`
	YourAnswer    []uuid.UUID            `json:"your_answer"`
	CorrectAnswer []uuid.UUID            `json:"correct_answer"`
	Options       []ExamResultOptionView `json:"options"`
}
type ExamResultOptionView struct {
	OptionID     uuid.UUID  `json:"option_id"`
	OptionText   string     `json:"option_text"`
	IsCorrect    bool       `json:"is_correct"`
	Side         *string    `json:"side"`
	MatchingPair *uuid.UUID `json:"matching_pair"`
}

type GetMyExamAttemptsResponse struct {
	Attempts []ExamAttemptSummary `json:"attempts"`
	Total    int                  `json:"total"`
}
type ExamAttemptSummary struct {
	AttemptID    uuid.UUID  `json:"attempt_id"`
	ExamID       uuid.UUID  `json:"exam_id"`
	ExamTitle    string     `json:"exam_title"`
	CourseID     uuid.UUID  `json:"course_id"`
	CourseName   string     `json:"course_name"`
	Score        *float64   `json:"score"`
	PassingScore float64    `json:"passing_score"`
	Status       string     `json:"status"`
	StartedAt    time.Time  `json:"started_at"`
	EndedAt      *time.Time `json:"ended_at"`
	SubmittedAt  *time.Time `json:"submitted_at"`
}

type RecordTabSwitchRequest struct {
	Timestamp time.Time `json:"timestamp" binding:"required"`
}

type RecordTabSwitchResponse struct {
	LivesRemaining         int     `json:"lives_remaining"`
	TabSwitches            int     `json:"tab_switches"`
	IsDisqualified         bool    `json:"is_disqualified"`
	WarningMessage         string  `json:"warning_message"`
	DisqualificationReason *string `json:"disqualification_reason,omitempty"`
}

type LivesInfo struct {
	LivesRemaining int  `json:"lives_remaining"`
	TabSwitches    int  `json:"tab_switches"`
	IsDisqualified bool `json:"is_disqualified"`
}

type AdminExamDashboardResponse struct {
	ExamID                   uuid.UUID          `json:"exam_id"`
	ExamTitle                string             `json:"exam_title"`
	TotalParticipants        int64              `json:"total_participants"`
	DisqualifiedParticipants int64              `json:"disqualified_participants"`
	CheatingReports          int64              `json:"cheating_reports"`
	Leaderboard              []*LeaderboardItem `json:"leaderboard"`
}
type LeaderboardItem struct {
	Rank       int     `json:"rank"`
	TeamName   string  `json:"team_name"`
	Score      float64 `json:"score"`
	Duration   string  `json:"duration"`
	Violence   int     `json:"violence"`
	SchoolName string  `json:"school_name"`
	Status     string  `json:"status"`
}

type UpcomingExamResponse struct {
	PastExams     []ExamSummary `json:"past_exams"`
	OngoingExams  *ExamSummary  `json:"ongoing_exams"`
	UpcomingExams []ExamSummary `json:"upcoming_exams"`
}

type ExamSummary struct {
	Title   string    `json:"title"`
	StartAt time.Time `json:"start_at"`
	Status  string    `json:"status"`
}

type GetExamDetailsTeacherResponse struct {
	ExamID               uuid.UUID                      `json:"exam_id"`
	CourseID             uuid.UUID                      `json:"course_id"`
	Title                string                         `json:"title"`
	Description          *string                        `json:"description"`
	ExamCode             string                         `json:"exam_code"`
	Duration             int                            `json:"duration"`
	PassingScore         float64                        `json:"passing_score"`
	StartTime            *time.Time                     `json:"start_time"`
	EndTime              *time.Time                     `json:"end_time"`
	MaxAttempts          int                            `json:"max_attempts"`
	TotalQuestionsInBank int                            `json:"total_questions_in_bank"`
	QuestionsToShow      int                            `json:"questions_to_show"`
	IsRandomOrder        bool                           `json:"is_random_order"`
	IsRandomSelection    bool                           `json:"is_random_selection"`
	CreatedAt            time.Time                      `json:"created_at"`
	UpdatedAt            time.Time                      `json:"updated_at"`
	Questions            []ExamQuestionDetailForTeacher `json:"questions"`
}
type ExamQuestionDetailForTeacher struct {
	QuestionID   uuid.UUID                 `json:"question_id"`
	QuestionText string                    `json:"question_text"`
	QuestionType string                    `json:"question_type"`
	Difficulty   string                    `json:"difficulty"`
	Points       int                       `json:"points"`
	ImageURL     *string                   `json:"image_url"`
	Sequence     int                       `json:"sequence"`
	Explanation  *string                   `json:"explanation"`
	Options      []ExamOptionDetailTeacher `json:"options"`
}
type ExamOptionDetailTeacher struct {
	OptionID     uuid.UUID  `json:"option_id"`
	OptionText   string     `json:"option_text"`
	IsCorrect    *bool      `json:"is_correct,omitempty"`
	Side         *string    `json:"side,omitempty"`
	MatchingPair *uuid.UUID `json:"matching_pair,omitempty"`
	Sequence     int        `json:"sequence"`
}

type GetAllExamsResponse struct {
	ExamID uuid.UUID `json:"exam_id"`
	Title  string    `json:"title"`
}

type GetDisqualifiedParticipantsResponse struct {
	ExamID                   uuid.UUID                 `json:"exam_id"`
	Title                    string                    `json:"title"`
	TotalDisqualified        int                       `json:"total_disqualified"`
	DisqualifiedParticipants []DisqualifiedParticipant `json:"disqualified_participants"`
}

type DisqualifiedParticipant struct {
	AttemptID              uuid.UUID         `json:"attempt_id"`
	TeamName               string            `json:"team_name"`
	School                 string            `json:"school"`
	TotalTabSwitches       int               `json:"total_tab_switches"`
	TabSwitchDetails       []TabSwitchDetail `json:"tab_switch_details"`
	DisqualifiedAt         *time.Time        `json:"disqualified_at"`
	DisqualificationReason string            `json:"disqualification_reason"`
}

type GetCheatingReportResponse struct {
	ExamID             uuid.UUID           `json:"exam_id"`
	ExamTitle          string              `json:"exam_title"`
	TotalSuspicious    int                 `json:"total_suspicious"`
	SuspiciousAttempts []SuspiciousAttempt `json:"suspicious_attempts"`
}
type SuspiciousAttempt struct {
	TeamName         string            `json:"team_name"`
	School           string            `json:"school"`
	TabSwitches      int               `json:"tab_switches"`
	TabSwitchDetails []TabSwitchDetail `json:"tab_switch_details"`
}
type TabSwitchDetail struct {
	SwitchNumber int       `json:"switch_number"`
	SwitchedAt   time.Time `json:"switched_at"`
	TimeElapsed  string    `json:"time_elapsed"`
}

type ExamAttemptParam struct {
	AttemptID uuid.UUID `json:"-"`
}
