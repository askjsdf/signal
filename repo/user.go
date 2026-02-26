package repo

import (
	"github.com/0x2e/fusion/model"
	"gorm.io/gorm"
)

type User struct {
	db *gorm.DB
}

func NewUser(db *gorm.DB) *User {
	return &User{db: db}
}

func (u *User) List() ([]*model.User, error) {
	users := make([]*model.User, 0)
	err := u.db.Order("id").Find(&users).Error
	return users, err
}

func (u *User) Get(id uint) (*model.User, error) {
	var user model.User
	err := u.db.First(&user, id).Error
	return &user, err
}

func (u *User) GetByUsername(username string) (*model.User, error) {
	var user model.User
	err := u.db.Where("username = ?", username).First(&user).Error
	return &user, err
}

func (u *User) Create(user *model.User) error {
	return u.db.Create(user).Error
}

func (u *User) Update(id uint, user *model.User) error {
	return u.db.Model(&model.User{}).Where("id = ?", id).Updates(user).Error
}

func (u *User) Delete(id uint) error {
	return u.db.Delete(&model.User{}, id).Error
}
