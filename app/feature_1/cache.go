package feature1

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"

	"github.com/RatchagridMek/go_template/app/model"
)

type FeatureCache interface {
	CacheDoSomething(context context.Context, userId string) (*model.UserModel, error)
	SetCacheDoSomething(context context.Context, userId string, value model.UserModel) error
}

type featureCache struct {
	redisClient redis.UniversalClient
}

func NewFeatureCache(redisClient redis.UniversalClient) FeatureCache {
	return &featureCache{redisClient: redisClient}
}

func (c *featureCache) CacheDoSomething(context context.Context, userId string) (*model.UserModel, error) {
	var userData model.UserModel
	key := buildKey(userId)
	value, err := c.redisClient.Get(context, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	err = json.Unmarshal([]byte(value), &userData)
	if err != nil {
		return nil, err
	}
	return &userData, nil
}

func (c *featureCache) SetCacheDoSomething(context context.Context, userId string, value model.UserModel) error {
	key := buildKey(userId)
	valueJson, err := json.Marshal(value)
	// hardcase because value type is safety already
	if err != nil {
		return err
	}
	err = c.redisClient.Set(context, key, valueJson, 0).Err()
	if err != nil {
		return err
	}
	return nil

}

func buildKey(userId string) string {
	return fmt.Sprintf("feature1:do_something:%s", userId)
}
