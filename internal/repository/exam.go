package repository

import (
	"fmt"
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IExamRepository interface {
	CreateExam(tx *gorm.DB, exam *entity.Exam) error
	CreateExamAttempt(tx *gorm.DB, attempt *entity.ExamAttempt) error
	GetExam(tx *gorm.DB, param model.ExamParam) (*entity.Exam, error)
	GetExamByCourseID(tx *gorm.DB, courseID uuid.UUID) (*entity.Exam, error)
	GetUserExamAttempt(tx *gorm.DB, examID, userID uuid.UUID) (*entity.ExamAttempt, error)
	UpdateExam(tx *gorm.DB, exam *entity.Exam) error
	DeleteExam(tx *gorm.DB, examID uuid.UUID) error
	CountActiveAttempts(tx *gorm.DB, examID uuid.UUID) (int64, error)
	CountUserExamAttempts(tx *gorm.DB, examID, userID uuid.UUID) (int, error)
	GetExamAttempts(tx *gorm.DB, examID uuid.UUID) ([]*entity.ExamAttempt, error)
	GetActiveExamAttempt(tx *gorm.DB, examID, userID uuid.UUID) (*entity.ExamAttempt, error)
	GetExamAttempt(tx *gorm.DB, attemptID uuid.UUID) (*entity.ExamAttempt, error)
	UpdateExamAttempt(tx *gorm.DB, attempt *entity.ExamAttempt) error
	GetUserExamAttempts(tx *gorm.DB, userID uuid.UUID) ([]*entity.ExamAttempt, error)
	DisqualifyExamAttempt(tx *gorm.DB, attemptID uuid.UUID, reason string) error
	GetExamDashboardMetrics(tx *gorm.DB, examID uuid.UUID) (int64, int64, int64, error)
	GetExamLeaderboard(tx *gorm.DB, examID uuid.UUID, limit int) ([]*model.LeaderboardItem, error)
	GetUpcomingExam(tx *gorm.DB) ([]*entity.Exam, error)
	GetCourseExam(tx *gorm.DB, courseID uuid.UUID) ([]*entity.Exam, error)
	GetAllExams(tx *gorm.DB) ([]*entity.Exam, error)
	GetDisqualifiedParticipants(tx *gorm.DB, examID uuid.UUID) ([]*entity.ExamAttempt, error)
	GetSuspiciousAttempts(tx *gorm.DB, examID uuid.UUID) ([]*entity.ExamAttempt, error)
	GetExamParticipants(tx *gorm.DB, examID uuid.UUID) ([]*entity.ELearningUser, error)
}

type ExamRepository struct {
	db *gorm.DB
}

func NewExamRepository(db *gorm.DB) IExamRepository {
	return &ExamRepository{db: db}
}

func (r *ExamRepository) CreateExam(tx *gorm.DB, exam *entity.Exam) error {
	err := tx.Create(exam).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *ExamRepository) CreateExamAttempt(tx *gorm.DB, attempt *entity.ExamAttempt) error {
	err := tx.Create(attempt).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *ExamRepository) UpdateExam(tx *gorm.DB, exam *entity.Exam) error {
	err := tx.Save(exam).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *ExamRepository) GetExamByCourseID(tx *gorm.DB, courseID uuid.UUID) (*entity.Exam, error) {
	var exam *entity.Exam
	err := tx.Where("course_id = ?", courseID).First(&exam).Error
	if err != nil {
		return nil, err
	}

	return exam, nil
}

func (r *ExamRepository) GetUserExamAttempt(tx *gorm.DB, examID, userID uuid.UUID) (*entity.ExamAttempt, error) {
	var attempt entity.ExamAttempt

	err := tx.Where("exam_id = ? AND elearning_user_id = ?", examID, userID).
		Order("created_at DESC").
		First(&attempt).Error
	return &attempt, err
}

func (r *ExamRepository) GetExam(tx *gorm.DB, param model.ExamParam) (*entity.Exam, error) {
	var exam *entity.Exam
	err := tx.Where(&param).First(&exam).Error
	if err != nil {
		return nil, err
	}

	return exam, nil
}

func (r *ExamRepository) GetUpcomingExam(tx *gorm.DB) ([]*entity.Exam, error) {
	var exams []*entity.Exam
	err := tx.Where("start_time IS NOT NULL AND end_time IS NOT NULL").
		Order("start_time ASC").
		Find(&exams).Error
	if err != nil {
		return nil, err
	}

	return exams, nil
}

func (r *ExamRepository) DeleteExam(tx *gorm.DB, examID uuid.UUID) error {
	err := tx.Where("exam_id = ?", examID).Delete(&entity.Exam{}).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *ExamRepository) CountActiveAttempts(tx *gorm.DB, examID uuid.UUID) (int64, error) {
	var count int64
	err := tx.Model(&entity.ExamAttempt{}).
		Where("exam_id = ? AND submitted_at IS NULL", examID).
		Count(&count).Error
	return count, err
}

func (r *ExamRepository) CountUserExamAttempts(tx *gorm.DB, examID, userID uuid.UUID) (int, error) {
	var count int64
	err := tx.Model(&entity.ExamAttempt{}).
		Where("exam_id = ? AND elearning_user_id = ?", examID, userID).
		Count(&count).Error
	return int(count), err
}

func (r *ExamRepository) GetExamAttempts(tx *gorm.DB, examID uuid.UUID) ([]*entity.ExamAttempt, error) {
	var attempts []*entity.ExamAttempt
	err := tx.Where("exam_id = ?", examID).Order("started_at DESC").Find(&attempts).Error
	if err != nil {
		return nil, err
	}

	return attempts, nil
}

func (r *ExamRepository) GetActiveExamAttempt(tx *gorm.DB, examID, userID uuid.UUID) (*entity.ExamAttempt, error) {
	var attempt entity.ExamAttempt
	err := tx.Where("exam_id = ? AND elearning_user_id = ? AND submitted_at IS NULL", examID, userID).
		First(&attempt).Error
	return &attempt, err
}

func (r *ExamRepository) GetExamAttempt(tx *gorm.DB, attemptID uuid.UUID) (*entity.ExamAttempt, error) {
	var attempt entity.ExamAttempt
	err := tx.Where("attempt_id = ?", attemptID).First(&attempt).Error
	if err != nil {
		return nil, err
	}

	return &attempt, nil
}

func (r *ExamRepository) UpdateExamAttempt(tx *gorm.DB, attempt *entity.ExamAttempt) error {
	err := tx.Save(attempt).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *ExamRepository) GetUserExamAttempts(tx *gorm.DB, userID uuid.UUID) ([]*entity.ExamAttempt, error) {
	var attempts []*entity.ExamAttempt
	err := tx.Where("elearning_user_id = ?", userID).
		Order("started_at DESC").
		Find(&attempts).Error
	return attempts, err
}

func (r *ExamRepository) DisqualifyExamAttempt(tx *gorm.DB, attemptID uuid.UUID, reason string) error {
	now := time.Now()
	zero := 0.0

	return tx.Model(&entity.ExamAttempt{}).
		Where("attempt_id = ?", attemptID).
		Updates(map[string]interface{}{
			"is_disqualified":         true,
			"disqualified_at":         now,
			"disqualification_reason": reason,
			"status":                  "submitted",
			"submitted_at":            now,
			"score":                   &zero,
		}).Error
}

func (r *ExamRepository) GetExamDashboardMetrics(tx *gorm.DB, examID uuid.UUID) (int64, int64, int64, error) {
	var totalParticipants int64
	var disqualified int64
	var cheatingReports int64

	err := tx.Model(&entity.ExamAttempt{}).
		Where("exam_id = ?", examID).
		Distinct("elearning_user_id").
		Count(&totalParticipants).Error
	if err != nil {
		return 0, 0, 0, err
	}

	err = tx.Model(&entity.ExamAttempt{}).
		Where("exam_id = ?", examID).
		Where("is_disqualified = ?", true).
		Count(&disqualified).Error
	if err != nil {
		return 0, 0, 0, err
	}

	err = tx.Model(&entity.TabSwitch{}).
		Joins("JOIN exam_attempts ON tab_switches.attempt_id = exam_attempts.attempt_id").
		Where("exam_attempts.exam_id = ?", examID).
		Count(&cheatingReports).Error

	if err != nil {
		return 0, 0, 0, err
	}

	return totalParticipants, disqualified, cheatingReports, nil
}

func (r *ExamRepository) GetExamLeaderboard(tx *gorm.DB, examID uuid.UUID, limit int) ([]*model.LeaderboardItem, error) {
	var items []*model.LeaderboardItem
	type QueryResult struct {
		TeamName        string
		MaxScore        float64
		DurationSeconds int
		TotalViolence   int
		SchoolName      string
		IsDisqualified  bool
	}

	var results []QueryResult
	query := tx.Table("exam_attempts as ea").
		Select("t.name as team_name, MAX(ea.score) as max_score, MIN(TIMESTAMPDIFF(SECOND, ea.started_at, ea.submitted_at)) as duration_seconds, COUNT(ts.tab_switch_id) as total_violence, s.name as school_name, MAX(ea.is_disqualified) as is_disqualified").
		Joins("LEFT JOIN tab_switches ts ON ea.attempt_id = ts.attempt_id").
		Joins("JOIN e_learning_users u ON ea.elearning_user_id = u.elearning_user_id").
		Joins("JOIN teams t ON u.elearning_user_id = t.elearning_user_id").
		Joins("JOIN schools s ON u.school_id = s.school_id").
		Where("ea.exam_id = ?", examID).
		Where("ea.submitted_at IS NOT NULL").
		Group("t.team_id, s.name, t.name").
		Order("max_score DESC, duration_seconds ASC, total_violence ASC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Scan(&results).Error
	if err != nil {
		return nil, err
	}

	rank := 1
	for _, res := range results {
		item := &model.LeaderboardItem{
			Rank:       rank,
			TeamName:   res.TeamName,
			Score:      res.MaxScore,
			Violence:   res.TotalViolence,
			SchoolName: res.SchoolName,
		}

		if res.IsDisqualified {
			item.Status = "Eliminated"
		} else if res.TotalViolence > 0 {
			item.Status = "Cheating Flagged"
		} else {
			item.Status = "Active"
		}

		hours := res.DurationSeconds / 3600
		minutes := (res.DurationSeconds % 3600) / 60
		seconds := res.DurationSeconds % 60
		item.Duration = fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
		items = append(items, item)
		rank++
	}

	return items, nil
}

func (r *ExamRepository) GetCourseExam(tx *gorm.DB, courseID uuid.UUID) ([]*entity.Exam, error) {
	var exams []*entity.Exam
	err := tx.Where("course_id = ?", courseID).Find(&exams).Error
	if err != nil {
		return nil, err
	}

	return exams, nil
}

func (r *ExamRepository) GetAllExams(tx *gorm.DB) ([]*entity.Exam, error) {
	var exams []*entity.Exam
	err := tx.Find(&exams).Error
	if err != nil {
		return nil, err
	}

	return exams, nil
}

func (r *ExamRepository) GetDisqualifiedParticipants(tx *gorm.DB, examID uuid.UUID) ([]*entity.ExamAttempt, error) {
	var attempts []*entity.ExamAttempt
	err := tx.Preload("TabSwitches").Where("exam_id = ? AND is_disqualified = ?", examID, true).
		Find(&attempts).Error

	if err != nil {
		return nil, err
	}

	return attempts, nil
}

func (r *ExamRepository) GetSuspiciousAttempts(tx *gorm.DB, examID uuid.UUID) ([]*entity.ExamAttempt, error) {
	var attempts []*entity.ExamAttempt
	err := tx.Preload("TabSwitches").Where("exam_id = ? AND is_disqualified = ?", examID, false).
		Find(&attempts).Order("created_at DESC").Error

	if err != nil {
		return nil, err
	}

	return attempts, nil
}

func (r *ExamRepository) GetExamParticipants(tx *gorm.DB, examID uuid.UUID) ([]*entity.ELearningUser, error) {
	var participants []*entity.ELearningUser

	var exam *entity.Exam
	err := tx.Where("exam_id = ?", examID).First(&exam).Error
	if err != nil {
		return nil, err
	}

	err = tx.Table("e_learning_users").
		Select("e_learning_users.*").
		Joins("JOIN course_enrollment ON e_learning_users.elearning_user_id = course_enrollment.elearning_user_id").
		Where("course_enrollment.course_id = ?", exam.CourseID).
		Preload("Team.TeamMembers").
		Find(&participants).Error
	if err != nil {
		return nil, err
	}

	return participants, nil
}
