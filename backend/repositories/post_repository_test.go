// repositories/post_repository_test.go
package repositories_test

import (
	"testing"
	"time"

	"backend/models"
	"backend/repositories"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	dsn := "host=localhost user=postgres password=didik123 dbname=one_photo_test port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	assert.NoError(t, err)

	db.AutoMigrate(&models.Post{})
	db.Exec("DELETE FROM posts")

	return db
}

func TestDeleteOlderThan(t *testing.T) {
	db := setupTestDB(t)
	repo := repositories.NewPostRepository(db)

	expired := time.Now().AddDate(0, 0, -8)
	fresh := time.Now().AddDate(0, 0, -3)

	db.Create(&models.Post{
		UserID:    1,
		CreatedAt: &expired,
	})

	db.Create(&models.Post{
		UserID:    1,
		CreatedAt: &fresh,
	})

	rows, err := repo.DeleteOlderThan(7)

	assert.NoError(t, err)
	assert.Equal(t, int64(1), rows)

	var remaining []models.Post
	db.Find(&remaining)
	assert.Len(t, remaining, 1)
}