package jobs

import (
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	"log"
	"time"
)

func CleanupExpiredSessions(repo *repository.Repository) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	log.Println("Session cleanup job started - running every 1 hour")

	for range ticker.C {
		db := mariadb.Connection
		tx := db.Begin()

		err := repo.UserSession.DeleteExpiredSessions(tx)
		if err != nil {
			log.Printf("Failed to cleanup expired sessions: %v", err)
			tx.Rollback()
			continue
		}

		err = tx.Commit().Error
		if err != nil {
			log.Printf("Failed to commit session cleanup: %v", err)
			continue
		}

		log.Println("Successfully cleaned up expired sessions")
	}
}
