package scheduler

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/internal/service"
	"log"
	"time"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

type ExamReminderScheduler struct {
	db                  *gorm.DB
	notificationService service.INotificationService
	examRepo            repository.IExamRepository
	cron                *cron.Cron
}

func NewExamReminderScheduler(
	db *gorm.DB,
	notificationService service.INotificationService,
	examRepo repository.IExamRepository,
) *ExamReminderScheduler {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		log.Fatal("Failed to load timezone:", err)
	}
	return &ExamReminderScheduler{
		db:                  db,
		notificationService: notificationService,
		examRepo:            examRepo,
		cron:                cron.New(cron.WithLocation(location)),
	}
}

func (s *ExamReminderScheduler) Start() {
	s.cron.AddFunc("0 8 * * *", s.checkExamReminders)
	s.cron.Start()
}

func (s *ExamReminderScheduler) checkExamReminders() {
	tx := s.db.Begin()
	defer tx.Rollback()

	now := time.Now()

	var exams []entity.Exam
	tomorrow := now.AddDate(0, 0, 1).Truncate(24 * time.Hour)
	threeDaysLater := now.AddDate(0, 0, 3).Truncate(24 * time.Hour)
	err := tx.Where("start_time >= ? AND start_time < ?", tomorrow, threeDaysLater).
		Find(&exams).Error
	if err != nil {
		return
	}

	for _, exam := range exams {
		daysUntil := int(exam.StartTime.Sub(now).Hours() / 24)

		if daysUntil <= 3 {
			_ = s.notificationService.NotifyExamReminder(
				exam.ExamID,
				exam.CourseID,
				exam.Title,
				daysUntil,
			)
		}
	}

	tx.Commit()
}
func (s *ExamReminderScheduler) Stop() {
	s.cron.Stop()
}
