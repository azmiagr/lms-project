package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IContentBlockRepository interface {
	CreateBlockContent(tx *gorm.DB, block *entity.ContentBlock) error
	GetNextSequence(tx *gorm.DB, contentID uuid.UUID) (int, error)
	UpdateBlockSequence(tx *gorm.DB, blockID uuid.UUID, sequence int) error
	GetContentBlock(tx *gorm.DB, param model.GetContentBlock) (*entity.ContentBlock, error)
	UpdateBlock(tx *gorm.DB, block *entity.ContentBlock) error
	DeleteBlock(tx *gorm.DB, blockID uuid.UUID) error
	CountBlocksByContentID(tx *gorm.DB, contentID uuid.UUID) (int64, error)
	GetBlocksWithDetails(tx *gorm.DB, contentID uuid.UUID) ([]*entity.ContentBlock, error)
}

type ContentBlockRepository struct {
	db *gorm.DB
}

func NewContentBlockRepository(db *gorm.DB) IContentBlockRepository {
	return &ContentBlockRepository{
		db: db,
	}
}

func (r *ContentBlockRepository) CreateBlockContent(tx *gorm.DB, block *entity.ContentBlock) error {
	err := tx.Create(block).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *ContentBlockRepository) GetNextSequence(tx *gorm.DB, contentID uuid.UUID) (int, error) {
	var maxSeq int
	tx.Model(&entity.ContentBlock{}).
		Where("content_id = ?", contentID).
		Select("COALESCE(MAX(sequence), 0)").
		Scan(&maxSeq)
	return maxSeq + 1, nil
}

func (r *ContentBlockRepository) UpdateBlockSequence(tx *gorm.DB, blockID uuid.UUID, sequence int) error {
	err := tx.Model(&entity.ContentBlock{}).
		Where("content_block_id = ?", blockID).
		Update("sequence", sequence).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ContentBlockRepository) GetContentBlock(tx *gorm.DB, param model.GetContentBlock) (*entity.ContentBlock, error) {
	var block entity.ContentBlock
	err := tx.Where(&param).
		Preload("Questions").
		First(&block).Error
	if err != nil {
		return nil, err
	}
	return &block, nil
}

func (r *ContentBlockRepository) UpdateBlock(tx *gorm.DB, block *entity.ContentBlock) error {
	err := tx.Save(block).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ContentBlockRepository) DeleteBlock(tx *gorm.DB, blockID uuid.UUID) error {
	err := tx.Delete(&entity.ContentBlock{}, "content_block_id = ?", blockID).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ContentBlockRepository) CountBlocksByContentID(tx *gorm.DB, contentID uuid.UUID) (int64, error) {
	var count int64
	err := tx.Model(&entity.ContentBlock{}).
		Where("content_id = ?", contentID).
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *ContentBlockRepository) GetBlocksWithDetails(tx *gorm.DB, contentID uuid.UUID) ([]*entity.ContentBlock, error) {
	var blocks []*entity.ContentBlock
	err := tx.Where("content_id = ?", contentID).
		Order("sequence ASC").
		Preload("Questions", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		Preload("Questions.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("sequence ASC")
		}).
		Find(&blocks).Error
	if err != nil {
		return nil, err
	}
	return blocks, nil
}
