package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"ecom-api/repo"
	"ecom-api/domain"
	"ecom-api/util"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	UserRepo repo.UserRepo
	JWT      *util.JWT
}

func (s *AuthService) Signup(ctx context.Context, name, email, password string) (*domain.User, string, error) {
	if name == "" || email == "" || len(password) < 8 {
		return nil, "", errors.New("invalid credentials: name, email are required and password must be at least 8 characters")
	}

	// Check if user already exists
	existingUser, _ := s.UserRepo.FindByEmail(ctx, email)
	if existingUser != nil {
		return nil, "", errors.New("user with this email already exists")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	user := &domain.User{
		Email:        email,
		PasswordHash: string(hash),
		Name:         name,
		Role:         "customer",
	}

	err = s.UserRepo.Create(ctx, user)
	if err != nil {
		return nil, "", err
	}

	// Generate JWT token
	token, err := s.JWT.Sign(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, "", err
	}

	// Don't return password hash
	user.PasswordHash = ""
	return user, token, nil
}

func (s *AuthService) Signin(ctx context.Context, email, password string) (*domain.User, string, error) {
	if email == "" || password == "" {
		return nil, "", errors.New("email and password are required")
	}

	user, err := s.UserRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil, "", errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", errors.New("invalid email or password")
	}

	token, err := s.JWT.Sign(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, "", err
	}

	// Don't return password hash
	user.PasswordHash = ""
	return user, token, nil
}

func (s *AuthService) GetProfile(ctx context.Context, userID string) (*domain.User, error) {
	user, err := s.UserRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Don't return password hash
	user.PasswordHash = ""
	return user, nil
}

func (s *AuthService) UpdateProfile(ctx context.Context, userID string, name, email string) (*domain.User, error) {
	user, err := s.UserRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Check if email is taken by another user
	if email != user.Email {
		existingUser, _ := s.UserRepo.FindByEmail(ctx, email)
		if existingUser != nil && existingUser.ID != userID {
			return nil, errors.New("email is already taken")
		}
	}

	user.Name = name
	user.Email = email

	err = s.UserRepo.Update(ctx, user)
	if err != nil {
		return nil, err
	}

	// Don't return password hash
	user.PasswordHash = ""
	return user, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error {
	if len(newPassword) < 8 {
		return errors.New("new password must be at least 8 characters")
	}

	user, err := s.UserRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
		return errors.New("current password is incorrect")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hash)
	return s.UserRepo.Update(ctx, user)
}

func (s *AuthService) RequestPasswordReset(ctx context.Context, email string) error {
	user, err := s.UserRepo.FindByEmail(ctx, email)
	if err != nil {
		// Don't reveal if email exists for security
		return nil
	}

	// Generate reset token
	token := s.generateResetToken()
	expiry := time.Now().Add(1 * time.Hour) // Token expires in 1 hour

	err = s.UserRepo.SetResetToken(ctx, email, token, expiry)
	if err != nil {
		return err
	}

	// TODO: Send email with reset link
	// For now, we'll just log it (in production, send actual email)
	fmt.Printf("Password reset token for %s: %s\n", email, token)

	return nil
}

func (s *AuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	if len(newPassword) < 8 {
		return errors.New("password must be at least 8 characters")
	}

	user, err := s.UserRepo.FindByResetToken(ctx, token)
	if err != nil {
		return errors.New("invalid or expired reset token")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hash)
	err = s.UserRepo.Update(ctx, user)
	if err != nil {
		return err
	}

	// Clear the reset token
	return s.UserRepo.ClearResetToken(ctx, user.ID)
}

func (s *AuthService) VerifyEmail(ctx context.Context, userID string) error {
	return s.UserRepo.VerifyEmail(ctx, userID)
}

func (s *AuthService) RefreshToken(ctx context.Context, userID string) (string, error) {
	user, err := s.UserRepo.FindByID(ctx, userID)
	if err != nil {
		return "", err
	}

	return s.JWT.Sign(user.ID, user.Email, user.Role)
}

func (s *AuthService) generateResetToken() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
