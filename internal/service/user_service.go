package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/itsAadi1/ainyx-solutions-intern-assignment/internal/models"
	"github.com/itsAadi1/ainyx-solutions-intern-assignment/internal/repository"
)

const dateLayout = "2006-01-02"

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

/*
	Utility functions
*/

// CalculateAge calculates age from date of birth
func CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	if now.YearDay() < dob.YearDay() {
		age--
	}

	return age
}

// ToUserWriteResponse converts User model to API response (does not include calculated age)
func ToUserWriteResponse(user *models.User) *models.UserWriteResponse {
	return &models.UserWriteResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.DOB.Format(dateLayout),
	}
}

// ToUserResponse converts User model to API response
func ToUserResponse(user *models.User) *models.UserResponse {
	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.DOB.Format(dateLayout),
		Age:  CalculateAge(user.DOB),
	}
}

/*
	Service methods
*/

// CreateUser creates a new user
func (s *UserService) CreateUser(req *models.CreateUserRequest) (*models.UserWriteResponse, error) {
	dob, err := time.Parse(dateLayout, req.DOB)
	if err != nil {
		return nil, fmt.Errorf("invalid dob format (expected YYYY-MM-DD): %w", err)
	}

	user, err := s.repo.CreateUser(req.Name, dob)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return ToUserWriteResponse(user), nil
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(id int) (*models.UserResponse, error) {
	user, err := s.repo.GetUserByID(id)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return ToUserResponse(user), nil
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(id int, req *models.UpdateUserRequest) (*models.UserWriteResponse, error) {
	dob, err := time.Parse(dateLayout, req.DOB)
	if err != nil {
		return nil, fmt.Errorf("invalid dob format (expected YYYY-MM-DD): %w", err)
	}

	user, err := s.repo.UpdateUser(id, req.Name, dob)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return ToUserWriteResponse(user), nil
}

// DeleteUser deletes a user by ID
func (s *UserService) DeleteUser(id int) error {
	if err := s.repo.DeleteUser(id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// ListUsers returns paginated users
func (s *UserService) ListUsers(page, pageSize int) (*models.ListUsersResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize

	users, err := s.repo.ListUsers(pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	total, err := s.repo.CountUsers()
	if err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	totalPages := (total + pageSize - 1) / pageSize
	if totalPages == 0 {
		totalPages = 1
	}

	userResponses := make([]models.UserResponse, len(users))
	for i := range users {
		userResponses[i] = *ToUserResponse(&users[i])
	}

	return &models.ListUsersResponse{
		Users:      userResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// ValidateUserExists checks whether a user exists
func (s *UserService) ValidateUserExists(id int) error {
	if _, err := s.repo.GetUserByID(id); err != nil {
		return errors.New("user not found")
	}
	return nil
}
