package feature1

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/RatchagridMek/go_template/app/model"
)

type FeatureStorage interface {
	StorageDoSomething(context context.Context, userId string) (*model.UserDataModel, error)
	FindAllUser(context context.Context) ([]model.UserDataModel, error)
}

type featureStorage struct {
	db *gorm.DB
}

func NewFeatureStorage(db *gorm.DB) FeatureStorage {
	return &featureStorage{db: db}
}

func (s *featureStorage) StorageDoSomething(context context.Context, userId string) (*model.UserDataModel, error) {
	var userDataModel model.UserDataModel
	result := s.db.Where("user_id = ?", userId).Find(&userDataModel)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &userDataModel, nil
}

func (s *featureStorage) FindAllUser(context context.Context) ([]model.UserDataModel, error) {
	var userDataModel []model.UserDataModel
	result := s.db.Find(&userDataModel)
	if result.Error != nil {
		return nil, result.Error
	}
	return userDataModel, nil
}
