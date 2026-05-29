package services

import (
	"errors"

	"backend/models"
	"backend/repositories"

	"gorm.io/gorm"
)

type UserService struct {
	users   *repositories.UserRepository
	posts   *repositories.PostRepository
	follows *repositories.FollowRepository
}

func NewUserService(
	users *repositories.UserRepository,
	posts *repositories.PostRepository,
	follows *repositories.FollowRepository,
) *UserService {
	return &UserService{users: users, posts: posts, follows: follows}
}

func (s *UserService) GetProfile(username string, requesterID int) (*models.UserProfile, error) {
	user, err := s.users.FindByUsername(username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	followersCount, err := s.follows.CountFollowers(user.ID)
	if err != nil {
		return nil, err
	}

	isFollowing := false
	if requesterID != 0 {
		isFollowing, err = s.follows.IsFollowing(requesterID, user.ID)
		if err != nil {
			return nil, err
		}
	}

	includePrivate := requesterID == user.ID || isFollowing
	recentPosts, err := s.posts.GetRecentByUser(user.ID, includePrivate, 2, requesterID)
	if err != nil {
		return nil, err
	}

	topPosts, err := s.posts.GetTopByUser(user.ID, includePrivate, 5, requesterID)
	if err != nil {
		return nil, err
	}

	return &models.UserProfile{
		ID:             user.ID,
		Username:       user.Username,
		AvatarURL:      user.AvatarURL,
		DateJoined:     user.CreatedAt.Format("January 2006"),
		FollowersCount: int(followersCount),
		IsFollowing:    isFollowing,
		RecentPosts:    recentPosts,
		TopPosts:       topPosts,
	}, nil
}

func (s *UserService) GetFollowers(username string) ([]models.Follower, error) {
	user, err := s.users.FindByUsername(username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.follows.GetFollowers(user.ID)
}
