package repository

import (
	"github.com/azmiagr/lms-project/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ITabSwitchRepository interface {
	CreateTabSwitch(tx *gorm.DB, tabSwitch *entity.TabSwitch) error
	GetTabSwitchesByAttemptID(tx *gorm.DB, attemptID uuid.UUID) ([]*entity.TabSwitch, error)
	CountTabSwitches(tx *gorm.DB, attemptID uuid.UUID) (int64, error)
}

type TabSwitchRepository struct {
	db *gorm.DB
}

func NewTabSwitchRepository(db *gorm.DB) ITabSwitchRepository {
	return &TabSwitchRepository{db: db}
}

func (r *TabSwitchRepository) CreateTabSwitch(tx *gorm.DB, tabSwitch *entity.TabSwitch) error {
	err := tx.Create(tabSwitch).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *TabSwitchRepository) GetTabSwitchesByAttemptID(tx *gorm.DB, attemptID uuid.UUID) ([]*entity.TabSwitch, error) {
	var tabSwitches []*entity.TabSwitch
	err := tx.Where("attempt_id = ?", attemptID).
		Order("switch_at ASC").
		Find(&tabSwitches).Error
	return tabSwitches, err
}

func (r *TabSwitchRepository) CountTabSwitches(tx *gorm.DB, attemptID uuid.UUID) (int64, error) {
	var count int64
	err := tx.Model(&entity.TabSwitch{}).
		Where("attempt_id = ?", attemptID).
		Count(&count).Error
	return count, err
}
