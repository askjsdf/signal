package repo

import (
	"github.com/0x2e/fusion/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DailyBrief struct {
	db *gorm.DB
}

func NewDailyBrief(db *gorm.DB) *DailyBrief {
	return &DailyBrief{db: db}
}

func (r *DailyBrief) List(limit, offset int) ([]model.DailyBrief, int64, error) {
	var briefs []model.DailyBrief
	var total int64

	if err := r.db.Model(&model.DailyBrief{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	query := r.db.Order("date DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&briefs).Error; err != nil {
		return nil, 0, err
	}

	return briefs, total, nil
}

func (r *DailyBrief) ListByUserID(userID uint, limit, offset int) ([]model.DailyBrief, int64, error) {
	var briefs []model.DailyBrief
	var total int64

	if err := r.db.Model(&model.DailyBrief{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	query := r.db.Where("user_id = ?", userID).Order("date DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&briefs).Error; err != nil {
		return nil, 0, err
	}

	return briefs, total, nil
}

func (r *DailyBrief) GetByDate(date string) (*model.DailyBrief, error) {
	var brief model.DailyBrief
	if err := r.db.Where("date = ?", date).First(&brief).Error; err != nil {
		return nil, err
	}
	return &brief, nil
}

func (r *DailyBrief) GetByDateAndUserID(date string, userID uint) (*model.DailyBrief, error) {
	var brief model.DailyBrief
	if err := r.db.Where("date = ? AND user_id = ?", date, userID).First(&brief).Error; err != nil {
		return nil, err
	}
	return &brief, nil
}

func (r *DailyBrief) Get(id uint) (*model.DailyBrief, error) {
	var brief model.DailyBrief
	if err := r.db.First(&brief, id).Error; err != nil {
		return nil, err
	}
	return &brief, nil
}

func (r *DailyBrief) Upsert(brief *model.DailyBrief) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "date"}},
		UpdateAll: true,
	}).Create(brief).Error
}

func (r *DailyBrief) Delete(id uint) error {
	return r.db.Delete(&model.DailyBrief{}, id).Error
}

func (r *DailyBrief) DeleteByUserID(id uint, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.DailyBrief{}).Error
}
