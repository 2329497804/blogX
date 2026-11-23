package user_service

import "github.com/2329497804/blogX-server/models"

type UserService struct {
	models.UserModel
}

func NewUserService(u models.UserModel) *UserService {
	return &UserService{UserModel: u}
}
