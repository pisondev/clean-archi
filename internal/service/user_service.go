package service

import (
	"errors"
	"strings"

	"github.com/pisondev/clean-archi/internal/model"
	"github.com/pisondev/clean-archi/internal/repository"
	"gorm.io/gorm"
)

var (
	ErrNameRequired     = errors.New("name is required")
	ErrEmailRequired    = errors.New("email is required")
	ErrEmailAlreadyUsed = errors.New("email already used")
	ErrUserNotFound     = errors.New("user not found")
)

type CreateUserInput struct {
	Name  string
	Email string
}

type UpdateUserInput struct {
	Name  string
	Email string
}

type UserResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserService interface {
	CreateUser(input CreateUserInput) (*UserResponse, error)
	GetUsers() ([]UserResponse, error)
	GetUserByID(id uint) (*UserResponse, error)
	UpdateUser(id uint, input UpdateUserInput) (*UserResponse, error)
	DeleteUser(id uint) error
}

type userService struct {
	userRepository repository.UserRepository
}

func NewUserService(userRepository repository.UserRepository) UserService {
	return &userService{
		userRepository: userRepository,
	}
}

func (s *userService) CreateUser(input CreateUserInput) (*UserResponse, error) {
	if strings.TrimSpace(input.Name) == "" {
		return nil, ErrNameRequired
	}

	if strings.TrimSpace(input.Email) == "" {
		return nil, ErrEmailRequired
	}

	existingUser, err := s.userRepository.FindByEmail(strings.TrimSpace(input.Email))
	if err != nil {
		return nil, err
	}

	if existingUser != nil {
		return nil, ErrEmailAlreadyUsed
	}

	user := model.User{
		Name:  strings.TrimSpace(input.Name),
		Email: strings.TrimSpace(input.Email),
	}

	createdUser, err := s.userRepository.Create(user)
	if err != nil {
		return nil, err
	}

	return toUserResponse(*createdUser), nil
}

func (s *userService) GetUsers() ([]UserResponse, error) {
	users, err := s.userRepository.FindAll()
	if err != nil {
		return nil, err
	}

	responses := make([]UserResponse, 0, len(users))
	for _, user := range users {
		responses = append(responses, *toUserResponse(user))
	}

	return responses, nil
}

func (s *userService) GetUserByID(id uint) (*UserResponse, error) {
	user, err := s.userRepository.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return toUserResponse(*user), nil
}

func (s *userService) UpdateUser(id uint, input UpdateUserInput) (*UserResponse, error) {
	if strings.TrimSpace(input.Name) == "" {
		return nil, ErrNameRequired
	}

	if strings.TrimSpace(input.Email) == "" {
		return nil, ErrEmailRequired
	}

	user, err := s.userRepository.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	existingUser, err := s.userRepository.FindByEmail(strings.TrimSpace(input.Email))
	if err != nil {
		return nil, err
	}

	if existingUser != nil && existingUser.ID != user.ID {
		return nil, ErrEmailAlreadyUsed
	}

	user.Name = strings.TrimSpace(input.Name)
	user.Email = strings.TrimSpace(input.Email)

	updatedUser, err := s.userRepository.Update(*user)
	if err != nil {
		return nil, err
	}

	return toUserResponse(*updatedUser), nil
}

func (s *userService) DeleteUser(id uint) error {
	_, err := s.userRepository.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	return s.userRepository.Delete(id)
}

func toUserResponse(user model.User) *UserResponse {
	return &UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}
}
