package repository

import (
	"docker-gin/model"

	"gorm.io/gorm"
)

type WordRepo struct {
	db *gorm.DB
}

func NewWordRepo(db *gorm.DB) *WordRepo {
	return &WordRepo{db: db}
}

func (r *WordRepo) FindByUserAndWord(userID uint, word string) (*model.Word, error) {
	var w model.Word
	err := r.db.Where("user_id = ? AND word = ?", userID, word).First(&w).Error
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *WordRepo) Create(word *model.Word) error {
	return r.db.Create(word).Error
}

func (r *WordRepo) FindByUserID(userID uint, page, pageSize int) ([]model.Word, int64, error) {
	var words []model.Word
	var total int64

	query := r.db.Model(&model.Word{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&words).Error; err != nil {
		return nil, 0, err
	}

	return words, total, nil
}

func (r *WordRepo) SoftDelete(id, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Word{}).Error
}
