// repositories/post_repository_test.go
package repositories_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"backend/models"
	"backend/repositories"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
    // I-load ang .env file (dapat nasa root ng project)
    err := godotenv.Load()
    if err != nil {
        t.Log("Error loading .env file, using system environment variables")
    }

    // I-construct ang DSN gamit ang os.Getenv
    dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
        os.Getenv("DB_HOST"),
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASSWORD"),
        os.Getenv("DB_NAME"),
        os.Getenv("DB_PORT"),
    )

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