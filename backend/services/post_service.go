package services

import (
	"errors"
	"time"

	"backend/config"
	"backend/jobs"
	"backend/models"
	"backend/repositories"

	"gorm.io/gorm"
)

type PostService struct {
	posts      *repositories.PostRepository
	follows    *repositories.FollowRepository
	users      *repositories.UserRepository
	imageQueue chan<- jobs.ImageJob
	cfg        *config.Config
}

func NewPostService(
	posts *repositories.PostRepository,
	follows *repositories.FollowRepository,
	users *repositories.UserRepository,
	imageQueue chan<- jobs.ImageJob,
	cfg *config.Config,
) *PostService {
	return &PostService{
		posts:      posts,
		follows:    follows,
		users:      users,
		imageQueue: imageQueue,
		cfg:        cfg,
	}
}

type CreatePostInput struct {
	UserID         int
	Username       string
	Title          string
	IsPublic       bool
	TmpImagePath   string
	OutputFilename string
}

type CreatePostResult struct {
	PostID int
}

func (s *PostService) CreatePost(in CreatePostInput) (*CreatePostResult, error) {
	user, err := s.users.FindByID(in.UserID)
	if err != nil {
		return nil, err
	}

	loc := LocationForTimezone(user.Timezone)
	now := time.Now().In(loc)
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	endOfDay := startOfDay.Add(24 * time.Hour)

	todayCount, err := s.posts.CountToday(in.UserID, startOfDay.UTC(), endOfDay.UTC())
	if err != nil {
		return nil, err
	}
	if todayCount >= 1 {
		return nil, ErrDailyLimit
	}

	totalCount, err := s.posts.CountByUser(in.UserID)
	if err != nil {
		return nil, err
	}
	if totalCount >= 7 {
		return nil, ErrMaxPosts
	}

	post := &models.Post{
		UserID:   in.UserID,
		ImageURL: "",
		Title:    in.Title,
		IsPublic: in.IsPublic,
	}
	if err := s.posts.Create(post); err != nil {
		return nil, err
	}

	s.imageQueue <- jobs.ImageJob{
		TmpPath: in.TmpImagePath,
		Output:  in.OutputFilename,
		PostID:  post.ID,
		UserID:  in.UserID,
	}

	return &CreatePostResult{PostID: post.ID}, nil
}

func (s *PostService) GetFeed(viewerID int) ([]models.Post, error) {
	return s.posts.GetFeed(viewerID)
}

func (s *PostService) GetPost(postID int, viewerID int) (*models.Post, error) {
	post, err := s.posts.GetByID(postID, viewerID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return post, nil
}

func (s *PostService) React(userID, postID int, isLike bool) error {
	ownerID, err := s.posts.GetOwnerID(postID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if ownerID == userID {
		return ErrSelfReact
	}

	db := s.posts.DB()
	return db.Transaction(func(tx *gorm.DB) error {
		var existing models.Reaction
		err := tx.Where("user_id = ? AND post_id = ?", userID, postID).First(&existing).Error
		hadReaction := err == nil

		if hadReaction {
			if existing.IsLike == isLike {
				if err := tx.Delete(&existing).Error; err != nil {
					return err
				}
				if isLike {
					return tx.Model(&models.Post{}).Where("id = ?", postID).
						Update("likes_count", gorm.Expr("GREATEST(0, likes_count - 1)")).Error
				}
				return tx.Model(&models.Post{}).Where("id = ?", postID).
					Update("dislikes_count", gorm.Expr("GREATEST(0, dislikes_count - 1)")).Error
			}

			if err := tx.Model(&existing).Updates(map[string]interface{}{
				"is_like":    isLike,
				"updated_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
				return err
			}
			if isLike {
				return tx.Model(&models.Post{}).Where("id = ?", postID).Updates(map[string]interface{}{
					"likes_count":    gorm.Expr("likes_count + 1"),
					"dislikes_count": gorm.Expr("GREATEST(0, dislikes_count - 1)"),
				}).Error
			}
			return tx.Model(&models.Post{}).Where("id = ?", postID).Updates(map[string]interface{}{
				"dislikes_count": gorm.Expr("dislikes_count + 1"),
				"likes_count":    gorm.Expr("GREATEST(0, likes_count - 1)"),
			}).Error
		}

		reaction := models.Reaction{UserID: userID, PostID: postID, IsLike: isLike}
		if err := tx.Create(&reaction).Error; err != nil {
			return err
		}
		if isLike {
			if err := tx.Model(&models.Post{}).Where("id = ?", postID).
				Update("likes_count", gorm.Expr("likes_count + 1")).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Model(&models.Post{}).Where("id = ?", postID).
				Update("dislikes_count", gorm.Expr("dislikes_count + 1")).Error; err != nil {
				return err
			}
		}

		return s.follows.EnsureFollow(tx, userID, ownerID)
	})
}

func (s *PostService) UpdatePostImageURL(postID int, imageURL string) error {
	return s.posts.UpdateImageURL(postID, imageURL)
}

func (s *PostService) DeleteExpiredPosts() (int64, error) {
	return s.posts.DeleteOlderThan(7)
}
