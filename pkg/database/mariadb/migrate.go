package mariadb

import (
	"github.com/azmiagr/lms-project/entity"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&entity.ELearningRole{},
		&entity.OrganizerRole{},
		&entity.Province{},
		&entity.School{},
		&entity.City{},
		&entity.User{},
		&entity.ELearningUser{},
		&entity.OtpCode{},
		&entity.Team{},
		&entity.TeamMember{},
		&entity.Course{},
		&entity.Exam{},
		&entity.CourseEnrollment{},
		&entity.CourseTeaching{},
		&entity.Notification{},
		&entity.Topic{},
		&entity.Content{},
		&entity.ContentBlock{},
		&entity.Question{},
		&entity.Option{},
		&entity.QuizAttempts{},
		&entity.QuizConfiguration{},
		&entity.ExamAttempt{},
		&entity.AttemptQuestion{},
		&entity.QuizAnswer{},
		&entity.ExamAnswer{},
		&entity.ContentProgress{},
		&entity.ExpHistory{},
		&entity.Note{},
		&entity.TabSwitch{},
		&entity.UserSession{},
	)

	if err != nil {
		return err
	}

	return nil
}
