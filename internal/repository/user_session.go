package repository

import (
	"crypto/sha256"
	"encoding/hex"
	"github.com/azmiagr/lms-project/entity"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IUserSessionRepository interface {
	CreateUserSession(tx *gorm.DB, session *entity.UserSession) error
	GetUserSessionByTokenHash(tx *gorm.DB, tokenHash string) (*entity.UserSession, error)
	DeleteUserSession(tx *gorm.DB, elearningUserID uuid.UUID) error
	DeleteSessionByTokenHash(tx *gorm.DB, tokenHash string) error
	UpdateLastActivity(tx *gorm.DB, sessionID uuid.UUID) error
	DeleteExpiredSessions(tx *gorm.DB) error
}

type UserSessionRepository struct {
	db *gorm.DB
}

func NewUserSessionRepository(db *gorm.DB) IUserSessionRepository {
	return &UserSessionRepository{db: db}
}

func (r *UserSessionRepository) CreateUserSession(tx *gorm.DB, session *entity.UserSession) error {
	err := tx.Create(session).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *UserSessionRepository) GetUserSessionByTokenHash(tx *gorm.DB, tokenHash string) (*entity.UserSession, error) {
	var session *entity.UserSession
	err := tx.Where("token_hash = ? AND expired_at > ?", tokenHash, time.Now()).First(&session).Error
	if err != nil {
		return nil, err
	}

	return session, nil
}

func (r *UserSessionRepository) DeleteUserSession(tx *gorm.DB, elearningUserID uuid.UUID) error {
	err := tx.Where("elearning_user_id = ?", elearningUserID).Delete(&entity.UserSession{}).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *UserSessionRepository) DeleteSessionByTokenHash(tx *gorm.DB, tokenHash string) error {
	err := tx.Where("token_hash = ?", tokenHash).Delete(&entity.UserSession{}).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *UserSessionRepository) UpdateLastActivity(tx *gorm.DB, sessionID uuid.UUID) error {
	err := tx.Model(&entity.UserSession{}).
		Where("session_id = ?", sessionID).
		Update("last_activity", time.Now()).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *UserSessionRepository) DeleteExpiredSessions(tx *gorm.DB) error {
	err := tx.Where("expires_at < ?", time.Now()).Delete(&entity.UserSession{}).Error
	if err != nil {
		return err
	}

	return nil
}

func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
