package service

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"recruitment-agency/internal/model"
	"recruitment-agency/internal/repository"
)

type AdminService struct {
	admin     *repository.AdminRepository
	users     *repository.UserRepository
	vacancies *repository.VacancyRepository
	resumes   *repository.ResumeRepository
}

func NewAdminService(
	admin *repository.AdminRepository,
	users *repository.UserRepository,
	vacancies *repository.VacancyRepository,
	resumes *repository.ResumeRepository,
) *AdminService {
	return &AdminService{
		admin:     admin,
		users:     users,
		vacancies: vacancies,
		resumes:   resumes,
	}
}

func (s *AdminService) GetDashboardStats(ctx context.Context) (*model.DashboardStats, error) {
	stats, err := s.admin.GetDashboardStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("get dashboard stats: %w", err)
	}
	return stats, nil
}

func (s *AdminService) GetRecruiterKPIs(ctx context.Context) ([]*model.RecruiterKPI, error) {
	kpis, err := s.admin.GetRecruiterKPIs(ctx)
	if err != nil {
		return nil, fmt.Errorf("get recruiter KPIs: %w", err)
	}
	return kpis, nil
}

func (s *AdminService) GetAuditLog(ctx context.Context, limit int) ([]*model.AuditLog, error) {
	if limit <= 0 {
		limit = 100
	}
	logs, err := s.admin.GetAuditLog(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("get audit logs: %w", err)
	}
	return logs, nil
}

func (s *AdminService) ListUsers(ctx context.Context) ([]*model.User, error) {
	users, err := s.users.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	return users, nil
}

func (s *AdminService) ToggleUserActive(ctx context.Context, userID int) error {
	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user %d: %w", userID, err)
	}
	if err := s.users.SetActive(ctx, userID, !u.IsActive); err != nil {
		return fmt.Errorf("toggle user %d active: %w", userID, err)
	}
	return nil
}

func (s *AdminService) ResetPassword(ctx context.Context, userID int, newPassword string) error {
	if len(newPassword) < 6 {
		return ErrPasswordTooShort
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	if err := s.users.UpdatePassword(ctx, userID, string(hash)); err != nil {
		return fmt.Errorf("update user %d password: %w", userID, err)
	}
	return nil
}

func (s *AdminService) ListSkills(ctx context.Context) ([]model.Skill, error) {
	skills, err := s.admin.ListSkills(ctx)
	if err != nil {
		return nil, fmt.Errorf("list skills: %w", err)
	}
	return skills, nil
}

func (s *AdminService) CreateSkill(ctx context.Context, name, category string) (int, error) {
	name = strings.TrimSpace(name)
	category = strings.TrimSpace(category)
	if name == "" || category == "" {
		return 0, ErrRequiredFields
	}
	id, err := s.admin.CreateSkill(ctx, name, category)
	if err != nil {
		return 0, fmt.Errorf("create skill: %w", err)
	}
	return id, nil
}

func (s *AdminService) DeleteSkill(ctx context.Context, id int) error {
	if err := s.admin.DeleteSkill(ctx, id); err != nil {
		return fmt.Errorf("delete skill %d: %w", id, err)
	}
	return nil
}

func (s *AdminService) ListSpecialties(ctx context.Context) ([]model.Specialty, error) {
	specs, err := s.admin.ListSpecialties(ctx)
	if err != nil {
		return nil, fmt.Errorf("list specialties: %w", err)
	}
	return specs, nil
}

func (s *AdminService) CreateSpecialty(ctx context.Context, name string) (int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, ErrRequiredFields
	}
	id, err := s.admin.CreateSpecialty(ctx, name)
	if err != nil {
		return 0, fmt.Errorf("create specialty: %w", err)
	}
	return id, nil
}

func (s *AdminService) CloseVacancy(ctx context.Context, vacancyID, userID int) error {
	if err := s.admin.CloseVacancy(ctx, vacancyID, userID); err != nil {
		return fmt.Errorf("admin close vacancy %d: %w", vacancyID, err)
	}
	return nil
}

func (s *AdminService) ListRecruiters(ctx context.Context) ([]*model.Recruiter, error) {
	recs, err := s.admin.ListRecruiters(ctx)
	if err != nil {
		return nil, fmt.Errorf("list recruiters: %w", err)
	}
	return recs, nil
}

func (s *AdminService) ToggleResumePublic(ctx context.Context, resumeID int) error {
	res, err := s.resumes.GetByID(ctx, resumeID)
	if err != nil {
		return fmt.Errorf("get resume %d: %w", resumeID, err)
	}
	if err := s.admin.SetResumePublic(ctx, resumeID, !res.IsPublic); err != nil {
		return fmt.Errorf("toggle resume %d public: %w", resumeID, err)
	}
	return nil
}
