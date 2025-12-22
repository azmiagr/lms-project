package mariadb

import (
	"stuudi/entity"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&entity.ELearningRole{},
		&entity.OrganizerRole{},
		&entity.School{},
		&entity.Province{},
		&entity.City{},
		&entity.User{},
		&entity.ELearningUser{},
		&entity.OtpCode{},
		&entity.Team{},
		&entity.TeamMember{},
	)

	if err != nil {
		return err
	}

	return nil
}
