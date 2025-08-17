package services

import (
	"financial-system/internal/errors"
	"financial-system/internal/models"
	"financial-system/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

func (s *UserService) GetProfile(userID int) (*models.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) UpdateProfile(userID int, username, email string) (*models.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	// Check if username is already taken by another user
	if username != user.Username {
		if existingUser, err := s.userRepo.GetByUsername(username); err == nil && existingUser.ID != userID {
			return nil, errors.NewUsernameTakenError(username)
		}
	}

	// Check if email is already taken by another user
	if email != user.Email {
		if existingUser, err := s.userRepo.GetByEmail(email); err == nil && existingUser.ID != userID {
			return nil, errors.NewEmailTakenError(email)
		}
	}

	// Update user
	user.Username = username
	user.Email = email

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) ChangePassword(userID int, currentPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
		return errors.NewInvalidPasswordError()
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Update password
	user.PasswordHash = string(hashedPassword)
	return s.userRepo.Update(user)
}

// Custom errors moved to errors package 