package feature1

import (
	"context"

	"github.com/RatchagridMek/go_template/app/model"
)

type FeatureService interface {
	DoSomething(context.Context, model.Req[model.DoSomethingRequest]) (*model.UserModel, error)
}

type featureService struct {
	storage FeatureStorage
	cache   FeatureCache
}

func NewFeatureService(storage FeatureStorage, cache FeatureCache) FeatureService {
	return &featureService{storage: storage, cache: cache}
}

func (s *featureService) DoSomething(context context.Context, req model.Req[model.DoSomethingRequest]) (*model.UserModel, error) {
	var userData model.UserModel
	{
		userFromRedis, err := s.cache.CacheDoSomething(context, req.Body.UserId)
		if err != nil {
			return nil, err
		}
		if userFromRedis != nil {
			userData = *userFromRedis
		} else {
			dbData, err := s.storage.StorageDoSomething(context, req.Body.UserId)
			if err != nil {
				return nil, err
			}
			userData = model.UserModel{
				UserId:    dbData.UserId,
				Name:      dbData.Name,
				Age:       dbData.Age,
				Email:     dbData.Email,
				CreatedAt: dbData.CreatedAt,
				UpdatedAt: dbData.UpdatedAt,
			}
			err = s.cache.SetCacheDoSomething(context, req.Body.UserId, userData)
			if err != nil {
				return nil, err
			}
		}
	}
	return &userData, nil
}
