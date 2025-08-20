package feature1_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	feature1 "github.com/RatchagridMek/go_template/app/feature_1"
	"github.com/RatchagridMek/go_template/app/model"
)

type MockGormDB struct {
	realDB    *gorm.DB // A real Gorm DB (in-memory SQLite)
	mockError error    // The error we want to inject
}

func (m *MockGormDB) Where(query interface{}, args ...interface{}) *gorm.DB {
	// Set the error on the internal real DB instance before returning it
	m.realDB.Error = m.mockError
	m.realDB.RowsAffected = 0 // Reset rows affected for chaining start
	return m.realDB           // Return the real Gorm DB instance for chaining
}

func (m *MockGormDB) First(dest any, query ...any) *gorm.DB {
	if m.mockError != nil {
		m.realDB.Error = m.mockError // Propagate the mock error
		m.realDB.RowsAffected = 0
		return m.realDB
	}
	return m.realDB
}

// Find method for MockGormDB. Handles `db.Find(&slice)` operations.
func (m *MockGormDB) Find(dest any, conds ...any) (tx *gorm.DB) {
	if m.mockError != nil {
		m.realDB.Error = m.mockError
		m.realDB.RowsAffected = 0
		return m.realDB
	}
	return m.realDB
}

func (m *MockGormDB) SetMockError(err error) {
	m.mockError = err
}

func NewMockGormDB(t *testing.T) *MockGormDB {
	// Open a temporary in-memory SQLite DB. We use it to get a valid *gorm.DB object.
	tempDB, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to create temporary Gorm DB for mock: %v", err)
	}
	// AutoMigrate the temporary DB so that Gorm's internal Statement operations don't panic
	// Make sure to migrate all models that might be used by the mocked DBClient
	err = tempDB.AutoMigrate(&model.UserDataModel{})
	if err != nil {
		t.Fatalf("Failed to auto migrate temporary Gorm DB for mock: %v", err)
	}

	// Ensure the underlying realDB connection is closed when the test finishes
	t.Cleanup(func() {
		sqlDB, _ := tempDB.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	})

	return &MockGormDB{realDB: tempDB}
}

var db *gorm.DB

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to in-memory SQLite: %v", err)
	}

	err = db.AutoMigrate(&model.UserDataModel{})
	if err != nil {
		log.Fatalf("Failed to auto migrate database: %v", err)
	}

	t.Cleanup(func() {
		sqlDB, err := db.DB()
		if err != nil {
			fmt.Printf("Error getting underlying sql.DB to close: %v\n", err)
			return
		}
		if err := sqlDB.Close(); err != nil {
			fmt.Printf("Error closing database connection: %v\n", err)
		}
	})

	return db
}

func setupStorageTest(t *testing.T) {
	db = setupTestDB(t)
}

func TestStorageDoSomething_Success(t *testing.T) {
	setupStorageTest(t)
	initialUser := model.UserDataModel{
		UserId: "fetch_user_id_2",
		Name:   "Fetch User Two",
		Age:    30,
		Email:  "fetch.user2@example.com",
	}
	result := db.Create(&initialUser)
	if result.Error != nil {
		t.Fatalf("Failed to create initial user: %v", result.Error)
	}

	storage := feature1.NewFeatureStorage(db)
	fetchedUser, err := storage.StorageDoSomething(context.Background(), initialUser.UserId)
	if err != nil {
		t.Fatalf("Failed to fetch user by UserId: %v", err)
	}

	if fetchedUser.Id != initialUser.Id {
		t.Errorf("Expected fetched user ID %s, got %s", initialUser.Id, fetchedUser.Id)
	}
	if fetchedUser.Email != initialUser.Email {
		t.Errorf("Expected fetched user email %s, got %s", initialUser.Email, fetchedUser.Email)
	}
}

func TestStorageDoSomething_DataNotFound(t *testing.T) {
	setupStorageTest(t)
	storage := feature1.NewFeatureStorage(db)
	mockTestUser := "1"
	result, err := storage.StorageDoSomething(context.Background(), mockTestUser)
	if err != nil {
		t.Errorf("Expected error to be nil, but got: %v", err)
	}
	if result.Id != "" {
		t.Errorf("Expected result.Id to be empty string, but got: %s", result.Id)
	}
}

func TestStorageDoSomething_ErrorCase(t *testing.T) {
	mockDB := NewMockGormDB(t)

	// Define the specific error you want to simulate (e.g., a connection error)
	expectedErr := errors.New("simulated database connection lost error")

	// Inject this error into the mock DB
	mockDB.SetMockError(expectedErr)

	// Initialize your storage with the mock DB. Use your NewFeatureStorage constructor.
	storage := feature1.NewFeatureStorage(mockDB) // Use the constructor from your package

	ctx := context.Background()
	userID := "any_user_id" // The specific user ID doesn't matter for a general error

	// Call the function under test
	userData, err := storage.StorageDoSomething(ctx, userID)

	// Assert that the function returned an error
	if err == nil {
		t.Fatal("Expected an error from StorageDoSomething, but got nil")
	}

	// Assert that the returned error is the specific mocked error
	if !errors.Is(err, expectedErr) {
		t.Errorf("Expected error %v, but got %v", expectedErr, err)
	}

	// Assert that no user data was returned (nil, as per your function's error handling)
	if userData != nil {
		t.Errorf("Expected nil user data, but got: %+v", userData)
	}
}

func TestStorageFindAllUser_Success(t *testing.T) {
	setupStorageTest(t)
	initialUser := model.UserDataModel{
		UserId: "fetch_user_id_2",
		Name:   "Fetch User Two",
		Age:    30,
		Email:  "fetch.user2@example.com",
	}
	result := db.Create(&initialUser)
	if result.Error != nil {
		t.Fatalf("Failed to create initial user: %v", result.Error)
	}
	storage := feature1.NewFeatureStorage(db)
	users, err := storage.FindAllUser(context.Background())
	if err != nil {
		t.Fatalf("Failed to find all users: %v", err)
	}
	if len(users) != 1 {
		t.Errorf("Expected 1 users, but got %d", len(users))
	}
}

func TestStorageFindAllUser_ErrorCase(t *testing.T) {
	mockDB := NewMockGormDB(t)

	// Define the specific error you want to simulate (e.g., a connection error)
	expectedErr := errors.New("simulated database connection lost error")

	// Inject this error into the mock DB
	mockDB.SetMockError(expectedErr)

	// Initialize your storage with the mock DB. Use your NewFeatureStorage constructor.
	storage := feature1.NewFeatureStorage(mockDB)
	users, err := storage.FindAllUser(context.Background())
	if err == nil {
		t.Fatalf("Failed to find all users: %v", err)
	}
	if len(users) != 0 {
		t.Errorf("Expected 0 users, but got %d", len(users))
	}
}
