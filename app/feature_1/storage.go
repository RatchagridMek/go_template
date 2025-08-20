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

type DBClient interface {
	First(dest any, query ...any) *gorm.DB
	Where(query any, args ...any) *gorm.DB
	Find(dest any, conds ...any) (tx *gorm.DB)
}

type featureStorage struct {
	db DBClient
}

func NewFeatureStorage(db DBClient) FeatureStorage {
	return &featureStorage{db: db}
}

func (s *featureStorage) StorageDoSomething(context context.Context, userId string) (*model.UserDataModel, error) {
	var userDataModel model.UserDataModel
	result := s.db.Where("user_id = ?", userId).First(&userDataModel)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return &model.UserDataModel{}, nil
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
