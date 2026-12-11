package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"recruitment-agency/internal/model"
	"recruitment-agency/internal/repository"
)

var (
	ErrInvalidCredentials = errors.New("неверный email или пароль")
	ErrUserInactive       = errors.New("учётная запись деактивирована")
	ErrUserAlreadyExists  = errors.New("пользователь с таким email уже существует")
	ErrPasswordTooShort   = errors.New("пароль должен быть минимум 6 символов")
	ErrRequiredFields     = errors.New("заполните все обязательные поля")
	ErrAccessDenied       = errors.New("доступ запрещён")
	ErrNotFound           = errors.New("объект не найден")
)

type AuthService struct {
	users      *repository.UserRepository
	sessions   *repository.SessionRepository
	candidates *repository.CandidateRepository
	admin      *repository.AdminRepository
}

func NewAuthService(
	users *repository.UserRepository,
	sessions *repository.SessionRepository,
	candidates *repository.CandidateRepository,
	admin *repository.AdminRepository,
) *AuthService {
	return &AuthService{
		users:      users,
		sessions:   sessions,
		candidates: candidates,
		admin:      admin,
	}
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, *model.SessionData, error) {
	email = strings.TrimSpace(email)
	if email == "" || password == "" {
		return "", nil, ErrRequiredFields
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}
	if !user.IsActive {
		return "", nil, ErrUserInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	profileID := 0
	switch user.RoleName {
	case model.RoleCandidate:
		if cand, err := s.candidates.GetByUserID(ctx, user.ID); err == nil && cand != nil {
			profileID = cand.ID
		}
	case model.RoleEmployer:
		if empID, err := s.users.GetEmployerIDByUserID(ctx, user.ID); err == nil {
			profileID = empID
		}
	case model.RoleRecruiter:
		if recID, err := s.users.GetRecruiterIDByUserID(ctx, user.ID); err == nil {
			profileID = recID
		}
	}

	sessData := &model.SessionData{
		UserID:    user.ID,
		Email:     user.Email,
		Role:      user.RoleName,
		ProfileID: profileID,
	}

	token, err := s.sessions.Create(ctx, sessData)
	if err != nil {
		return "", nil, fmt.Errorf("create session: %w", err)
	}

	return token, sessData, nil
}

func (s *AuthService) RegisterCandidate(ctx context.Context, email, password, firstName, lastName string) (string, *model.SessionData, error) {
	email = strings.TrimSpace(email)
	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)

	if email == "" || password == "" || firstName == "" || lastName == "" {
		return "", nil, ErrRequiredFields
	}
	if len(password) < 6 {
		return "", nil, ErrPasswordTooShort
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", nil, fmt.Errorf("hash password: %w", err)
	}

	roleID, err := s.users.GetRoleIDByName(ctx, model.RoleCandidate)
	if err != nil {
		return "", nil, fmt.Errorf("get candidate role: %w", err)
	}

	userID, err := s.users.Create(ctx, email, string(hash), roleID)
	if err != nil {
		return "", nil, ErrUserAlreadyExists
	}

	candID, err := s.candidates.Create(ctx, &model.Candidate{
		UserID:    userID,
		FirstName: firstName,
		LastName:  lastName,
	})
	if err != nil {
		return "", nil, fmt.Errorf("create candidate profile: %w", err)
	}

	if s.admin != nil {
		details := fmt.Sprintf(`{"name":"%s %s","email":"%s","role":"candidate"}`, firstName, lastName, email)
		_ = s.admin.LogAction(ctx, "user", &userID, "user_registered", &userID, details)
	}

	sessData := &model.SessionData{
		UserID:    userID,
		Email:     email,
		Role:      model.RoleCandidate,
		ProfileID: candID,
	}

	token, err := s.sessions.Create(ctx, sessData)
	if err != nil {
		return "", nil, fmt.Errorf("create session after reg: %w", err)
	}

	return token, sessData, nil
}

func (s *AuthService) RegisterEmployer(ctx context.Context, email, password, companyName, contactPerson, contactPhone, inn string) (string, *model.SessionData, error) {
	email = strings.TrimSpace(email)
	companyName = strings.TrimSpace(companyName)
	contactPerson = strings.TrimSpace(contactPerson)

	if email == "" || password == "" || companyName == "" {
		return "", nil, ErrRequiredFields
	}
	if len(password) < 6 {
		return "", nil, ErrPasswordTooShort
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", nil, fmt.Errorf("hash password: %w", err)
	}

	roleID, err := s.users.GetRoleIDByName(ctx, model.RoleEmployer)
	if err != nil {
		return "", nil, fmt.Errorf("get employer role: %w", err)
	}

	userID, err := s.users.Create(ctx, email, string(hash), roleID)
	if err != nil {
		return "", nil, ErrUserAlreadyExists
	}

	empID, err := s.users.CreateEmployer(ctx, &model.Employer{
		UserID:        userID,
		CompanyName:   companyName,
		ContactPerson: contactPerson,
		ContactPhone:  contactPhone,
		INN:           inn,
	})
	if err != nil {
		return "", nil, fmt.Errorf("create employer profile: %w", err)
	}

	if s.admin != nil {
		details := fmt.Sprintf(`{"company":"%s","email":"%s","role":"employer"}`, companyName, email)
		_ = s.admin.LogAction(ctx, "user", &userID, "employer_registered", &userID, details)
	}

	sessData := &model.SessionData{
		UserID:    userID,
		Email:     email,
		Role:      model.RoleEmployer,
		ProfileID: empID,
	}

	token, err := s.sessions.Create(ctx, sessData)
	if err != nil {
		return "", nil, fmt.Errorf("create session after employer reg: %w", err)
	}

	return token, sessData, nil
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	if err := s.sessions.Delete(ctx, token); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
