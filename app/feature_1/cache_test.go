package feature1_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"testing"
	"time"

	redismock "github.com/go-redis/redismock/v9"
	"github.com/redis/go-redis/v9"

	feature1 "github.com/RatchagridMek/go_template/app/feature_1"
	"github.com/RatchagridMek/go_template/app/model"
)

var redisClient *redis.Client
var mock redismock.ClientMock

func setupCacheTest(t *testing.T) {
	redisClient, mock = redismock.NewClientMock()
}

func TestCacheDoSomething_Success(t *testing.T) {
	setupCacheTest(t)
	userId := "1"
	mock.ExpectGet(fmt.Sprintf("feature1:do_something:%s", userId)).SetVal("{\"userId\":\"u_abc_1\",\"Name\":\"Alice Smith\",\"Age\":30,\"Email\":\"alice.smith@example.com\",\"createdAt\":\"2025-08-18T11:20:49.444244+07:00\",\"updatedAt\":\"2025-08-18T11:20:49.444244+07:00\"}")
	cache := feature1.NewFeatureCache(redisClient)
	_, err := cache.CacheDoSomething(context.Background(), userId)
	if err != nil {
		t.Errorf("Expected error to be nil, but got: %v", err)
	}
}

func TestCacheDoSomething_DataNotFound(t *testing.T) {
	setupCacheTest(t)
	userId := "1"
	mock.ExpectGet(fmt.Sprintf("feature1:do_something:%s", userId)).SetErr(redis.Nil)
	cache := feature1.NewFeatureCache(redisClient)
	_, err := cache.CacheDoSomething(context.Background(), userId)
	if err != nil {
		t.Errorf("Expected error to be nil, but got: %v", err)
	}
}

func TestCacheDoSomething_ErrorRedis(t *testing.T) {
	setupCacheTest(t)
	userId := "1"
	mock.ExpectGet(fmt.Sprintf("feature1:do_something:%s", userId)).SetErr(errors.New("Test Error"))
	cache := feature1.NewFeatureCache(redisClient)
	_, err := cache.CacheDoSomething(context.Background(), userId)
	if err == nil {
		t.Errorf("Expected error not to be nil, but got: %v", err)
	}
}

func TestCacheDoSomething_ErrorUnMarshalData(t *testing.T) {
	setupCacheTest(t)
	userId := "1"
	mock.ExpectGet(fmt.Sprintf("feature1:do_something:%s", userId)).SetVal("{\"userId\":\"u_abc_1\",\"Name\":\"Alice Smith\",\"Age\":asdasda,\"Email\":\"alice.smith@example.com\",\"createdAt\":\"2025-08-18T11:20:49.444244+07:00\",\"updatedAt\":\"2025-08-18T11:20:49.444244+07:00\"}")
	cache := feature1.NewFeatureCache(redisClient)
	_, err := cache.CacheDoSomething(context.Background(), userId)
	if err == nil {
		t.Errorf("Expected error not to be nil, but got: %v", err)
	}
}

func TestSetCacheDoSomething_Success(t *testing.T) {
	setupCacheTest(t)
	userId := "1"
	mockModel := model.UserModel{
		UserId:    "u_abc_1",
		Name:      "Alice Smith",
		Age:       30,
		Email:     "alice.smith@example.com",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	jsonValue, err := json.Marshal(mockModel)
	if err != nil {
		t.Errorf("Expected error to be nil, but got: %v", err)
	}
	mock.ExpectSet(fmt.Sprintf("feature1:do_something:%s", userId), jsonValue, 0).SetVal("")
	cache := feature1.NewFeatureCache(redisClient)
	err = cache.SetCacheDoSomething(context.Background(), userId, mockModel)
	if err != nil {
		t.Errorf("Expected error to be nil, but got: %v", err)
	}
}

func TestSetCacheDoSomething_ErrorSetRedis(t *testing.T) {
	setupCacheTest(t)
	userId := "1"
	mockModel := model.UserModel{
		UserId:    "u_abc_1",
		Name:      "Alice Smith",
		Age:       math.MaxInt64,
		Email:     "alice.smith@example.com",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	jsonValue, err := json.Marshal(mockModel)
	if err != nil {
		t.Errorf("Expected error to be nil, but got: %v", err)
	}
	expectedError := errors.New("ABC")
	mock.ExpectSet(fmt.Sprintf("feature1:do_something:%s", userId), jsonValue, 0).SetErr(expectedError)
	cache := feature1.NewFeatureCache(redisClient)
	err = cache.SetCacheDoSomething(context.Background(), userId, mockModel)
	if err != expectedError {
		t.Errorf("Expected error not to be nil, but got: %v", err)
	}
}
