package handlers

import (
	"backend/config"
	"backend/services"
)

type Dependencies struct {
	Auth *services.AuthService
	Post *services.PostService
	User *services.UserService
	Cfg  *config.Config
}
