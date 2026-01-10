package model

import (
	"time"

	"github.com/google/uuid"
)

type CreateCourseRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
}

type CourseResponse struct {
	CourseID       uuid.UUID `json:"course_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	ImageURL       string    `json:"image_url"`
	EnrollmentCode string    `json:"enrollment_code"`
	CreatedAt      time.Time `json:"created_at"`
}

type BrowseCourseRequest struct {
	Page    int    `form:"page"`
	PerPage int    `form:"per_page"`
	Search  string `form:"search"`
}

type BrowseCourseResponse struct {
	Courses    []CourseCard       `json:"courses"`
	Pagination PaginationMetadata `json:"pagination"`
}

type CourseCard struct {
	CourseID           uuid.UUID `json:"course_id"`
	Name               string    `json:"name"`
	Description        string    `json:"description"`
	ImageURL           string    `json:"image_url"`
	EnrollmentCode     string    `json:"enrollment_code"`
	StudentCount       int       `json:"student_count"`
	IsEnrolled         bool      `json:"is_enrolled"`
	ProgressPercentage *float64  `json:"progress_percentage"` // NULL if not enrolled
	CreatedAt          time.Time `json:"created_at"`
}
type PaginationMetadata struct {
	CurrentPage int `json:"current_page"`
	PerPage     int `json:"per_page"`
	TotalItems  int `json:"total_items"`
	TotalPages  int `json:"total_pages"`
}

type EnrollCourseRequest struct {
	EnrollmentCode string `json:"enrollment_code" binding:"required"`
}

type EnrollCourseResponse struct {
	CourseID       uuid.UUID `json:"course_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	ImageURL       string    `json:"image_url"`
	EnrollmentCode string    `json:"enrollment_code"`
	EnrolledAt     time.Time `json:"enrolled_at"`
}

type MyEnrolledCourseResponse struct {
	Courses []EnrolledCourseCard `json:"courses"`
	Total   int                  `json:"total"`
}

type EnrolledCourseCard struct {
	CourseID           uuid.UUID `json:"course_id"`
	Name               string    `json:"name"`
	Description        string    `json:"description"`
	ImageURL           string    `json:"image_url"`
	ProgressPercentage float64   `json:"progress_percentage"`
	EnrolledAt         time.Time `json:"enrolled_at"`
	IsCompleted        bool      `json:"is_completed"`
}

type CourseDetailResponse struct {
	CourseID          uuid.UUID           `json:"course_id"`
	Name              string              `json:"name"`
	Description       string              `json:"description"`
	ImageURL          string              `json:"image_url"`
	Progress          ProgressInfo        `json:"progress"`
	Topics            []TopicWithContents `json:"topics"`
	Exam              *ExamInfo           `json:"exam"`
	Teachers          []UserInfo          `json:"teachers"`
	Participants      []UserInfo          `json:"participants"`
	TotalParticipants int                 `json:"total_participants"`
	LastAccessed      *time.Time          `json:"last_accessed"`
}

type ProgressInfo struct {
	CurrentExp int     `json:"current_exp"`
	TotalExp   int     `json:"total_exp"`
	Percentage float64 `json:"percentage"`
}

type TopicWithContents struct {
	TopicID     uuid.UUID     `json:"topic_id"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Sequence    int           `json:"sequence"`
	Status      string        `json:"status"`
	Contents    []ContentInfo `json:"contents"`
}

type ContentInfo struct {
	ContentID   uuid.UUID `json:"content_id"`
	Title       string    `json:"title"`
	Type        string    `json:"type"`
	Sequence    int       `json:"sequence"`
	IsCompleted bool      `json:"is_completed"`
}

type UserInfo struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
}

type ExamInfo struct {
	ExamID       uuid.UUID `json:"exam_id"`
	Title        string    `json:"title"`
	Descriptipn  string    `json:"descriptipn"`
	Duration     int       `json:"duration"`
	PassingScore int       `json:"passing_score"`
	Status       string    `json:"status"`
	UserScore    *int      `json:"user_score"`
	AttemptsLeft int       `json:"attempts_left"`
}

type GetCourse struct {
	CourseID uuid.UUID `json:"-"`
}

type MyTeachingCoursesResponse struct {
	Courses []TeachingCourseCard `json:"courses"`
	Total   int                  `json:"total"`
}

type TeachingCourseCard struct {
	CourseID       uuid.UUID `json:"course_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	ImageURL       string    `json:"image_url"`
	EnrollmentCode string    `json:"enrollment_code"`
	StudentCount   int       `json:"student_count"`
	CreatedAt      time.Time `json:"created_at"`
}

type AddCoTeacherRequest struct {
	TeacherEmail *string    `json:"teacher_email" binding:"omitempty,email"`
	TeacherID    *uuid.UUID `json:"teacher_id" binding:"omitempty"`
}

type AddCoTeacherResponse struct {
	TeacherID uuid.UUID `json:"teacher_id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	AddedAt   time.Time `json:"added_at"`
}

type UpdateCourseRequest struct {
	Name        *string `form:"name"`
	Description *string `form:"description"`
}

type UpdateCourseResponse struct {
	CourseID       uuid.UUID `json:"course_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	ImageURL       string    `json:"image_url"`
	EnrollmentCode string    `json:"enrollment_code"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type GetEnrolledStudentRequest struct {
	Page    int `form:"page"`
	PerPage int `form:"per_page"`
}

type GetEnrolledStudentResponse struct {
	Students   []EnrolledStudentInfo
	Pagination PaginationMetadata
}

type EnrolledStudentInfo struct {
	StudentID  uuid.UUID `json:"student_id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Team       *TeamInfo `json:"team"`
	EnrolledAt time.Time `json:"enrolled_at"`
}
type TeamInfo struct {
	TeamID      uuid.UUID    `json:"team_id"`
	TeamName    string       `json:"team_name"`
	MemberCount int          `json:"member_count"`
	Members     []MemberInfo `json:"members"`
}
type MemberInfo struct {
	MemberID uuid.UUID `json:"member_id"`
	Name     string    `json:"name"`
	Role     string    `json:"role"`
}
