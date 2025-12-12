package service

import (
	"e-commerce-api/config"
	"e-commerce-api/internal/app/repository"
	"e-commerce-api/internal/model"
	"e-commerce-api/pkg/utils"
	"e-commerce-api/viewmodel"
	"errors"
)

type UserService interface {
	Register(req *viewmodel.UserRegisterRequest) (*viewmodel.UserLoginResponse, error)
	Login(req *viewmodel.UserLoginRequest) (*viewmodel.UserLoginResponse, error)
	GetAllUsers() ([]viewmodel.UserResponse, error)
	GetProfile(userID uint) (*viewmodel.UserResponse, error)
	UpdateUser(userID uint, req *viewmodel.UserRegisterRequest) (*viewmodel.UserResponse, error)
	DeleteUser(userID uint) error
}

type userServiceImpl struct {
	userRepo repository.UserRepository
	cfg      *config.AppConfig
}

func NewUserService(repo repository.UserRepository, cfg *config.AppConfig) UserService {
	return &userServiceImpl{
		userRepo: repo,
		cfg:      cfg,
	}
}

func (s *userServiceImpl) Register(req *viewmodel.UserRegisterRequest) (*viewmodel.UserLoginResponse, error) {
	existingUser, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("email already exists")
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		IsAdmin:      false,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	token, err := utils.GenerateJWT(user.ID, s.cfg.JWTSecret)
	if err != nil {
		return nil, err
	}

	return &viewmodel.UserLoginResponse{
		User: viewmodel.UserResponse{
			BaseResponse: viewmodel.BaseResponse{ID: user.ID, CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt},
			FirstName:    user.FirstName,
			LastName:     user.LastName,
			Email:        user.Email,
			IsAdmin:      user.IsAdmin,
		},
		Token: token,
	}, nil
}

func (s *userServiceImpl) Login(req *viewmodel.UserLoginRequest) (*viewmodel.UserLoginResponse, error) {
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("invalid credentials")
	}

	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, errors.New("invalid credentials")
	}

	token, err := utils.GenerateJWT(user.ID, s.cfg.JWTSecret)
	if err != nil {
		return nil, err
	}

	return &viewmodel.UserLoginResponse{
		User: viewmodel.UserResponse{
			BaseResponse: viewmodel.BaseResponse{ID: user.ID, CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt},
			FirstName:    user.FirstName,
			LastName:     user.LastName,
			Email:        user.Email,
			IsAdmin:      user.IsAdmin,
		},
		Token: token,
	}, nil
}

func (s *userServiceImpl) GetAllUsers() ([]viewmodel.UserResponse, error) {
	users, err := s.userRepo.GetAll()
	if err != nil {
		return nil, err
	}

	var userResponses []viewmodel.UserResponse
	for _, user := range users {
		userResponses = append(userResponses, viewmodel.UserResponse{
			BaseResponse: viewmodel.BaseResponse{ID: user.ID, CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt},
			FirstName:    user.FirstName,
			LastName:     user.LastName,
			Email:        user.Email,
			IsAdmin:      user.IsAdmin,
		})
	}
	return userResponses, nil
}

func (s *userServiceImpl) GetProfile(userID uint) (*viewmodel.UserResponse, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	return &viewmodel.UserResponse{
		BaseResponse: viewmodel.BaseResponse{ID: user.ID, CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt},
		FirstName:    user.FirstName,
		LastName:     user.LastName,
		Email:        user.Email,
		IsAdmin:      user.IsAdmin,
	}, nil
}

func (s *userServiceImpl) UpdateUser(userID uint, req *viewmodel.UserRegisterRequest) (*viewmodel.UserResponse, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	user.FirstName = req.FirstName
	user.LastName = req.LastName
	user.Email = req.Email

	if req.Password != "" {
		hashedPassword, err := utils.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = hashedPassword
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return s.GetProfile(userID)
}

func (s *userServiceImpl) DeleteUser(userID uint) error {
	return s.userRepo.Delete(userID)
}
