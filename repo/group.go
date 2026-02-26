package repo

import (
	"errors"

	"github.com/0x2e/fusion/model"

	"gorm.io/gorm"
)

func NewGroup(db *gorm.DB) *Group {
	return &Group{
		db: db,
	}
}

type Group struct {
	db *gorm.DB
}

func (g Group) All() ([]*model.Group, error) {
	var res []*model.Group
	err := g.db.Find(&res).Error
	return res, err
}

func (g Group) AllByUserID(userID uint) ([]*model.Group, error) {
	var res []*model.Group
	err := g.db.Where("user_id = ?", userID).Find(&res).Error
	return res, err
}

func (g Group) Get(id uint) (*model.Group, error) {
	var res model.Group
	err := g.db.First(&res, id).Error
	return &res, err
}

func (g Group) Create(group *model.Group) error {
	return g.db.Create(group).Error
}

func (g Group) Update(id uint, group *model.Group) error {
	return g.db.Model(&model.Group{}).Where("id = ?", id).Updates(group).Error
}

func (g Group) UpdateByUserID(id uint, userID uint, group *model.Group) error {
	return g.db.Model(&model.Group{}).Where("id = ? AND user_id = ?", id, userID).Updates(group).Error
}

func (g Group) Delete(id uint) error {
	return g.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Feed{}).Where("group_id = ?", id).Update("group_id", 1).Error; err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}

		return tx.Delete(&model.Group{}, id).Error
	})
}

func (g Group) DeleteByUserID(id uint, userID uint) error {
	return g.db.Transaction(func(tx *gorm.DB) error {
		// First check if the group belongs to the user
		var group model.Group
		if err := tx.Where("id = ? AND user_id = ?", id, userID).First(&group).Error; err != nil {
			return err
		}
		// Move feeds to default group (id=1) for this user
		if err := tx.Model(&model.Feed{}).Where("group_id = ? AND user_id = ?", id, userID).Update("group_id", 1).Error; err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		return tx.Delete(&model.Group{}, id).Error
	})
}
