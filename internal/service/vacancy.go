package service

import (
	"context"
	"fmt"
	"strings"

	"recruitment-agency/internal/model"
	"recruitment-agency/internal/repository"
)

type VacancyService struct {
	vacancies *repository.VacancyRepository
	admin     *repository.AdminRepository
}

func NewVacancyService(
	vacancies *repository.VacancyRepository,
	admin *repository.AdminRepository,
) *VacancyService {
	return &VacancyService{
		vacancies: vacancies,
		admin:     admin,
	}
}

func (s *VacancyService) List(ctx context.Context, f repository.VacancyFilter) ([]*model.Vacancy, error) {
	vacancies, err := s.vacancies.List(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("list vacancies: %w", err)
	}
	return vacancies, nil
}

func (s *VacancyService) GetByID(ctx context.Context, id int) (*model.Vacancy, error) {
	v, err := s.vacancies.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get vacancy %d: %w", id, err)
	}
	return v, nil
}

func (s *VacancyService) Create(
	ctx context.Context,
	v *model.Vacancy,
	skillIDs []int,
	requiredMap map[int]bool,
) (int, error) {
	v.Title = strings.TrimSpace(v.Title)
	if v.Title == "" || v.EmployerID <= 0 {
		return 0, ErrRequiredFields
	}

	if v.Status == "" {
		v.Status = "open"
	}

	id, err := s.vacancies.Create(ctx, v)
	if err != nil {
		return 0, fmt.Errorf("create vacancy in db: %w", err)
	}

	if len(skillIDs) > 0 {
		if err := s.vacancies.SetSkills(ctx, id, skillIDs, requiredMap); err != nil {
			return id, fmt.Errorf("set vacancy skills: %w", err)
		}
	}

	if s.admin != nil {
		var uid *int
		if v.RecruiterID != nil {
			uid = v.RecruiterID
		}
		details := fmt.Sprintf(`{"title":"%s","employer_id":%d,"format":"%s"}`, v.Title, v.EmployerID, v.WorkFormat)
		_ = s.admin.LogAction(ctx, "vacancy", &id, "vacancy_created", uid, details)
	}

	return id, nil
}

func (s *VacancyService) Update(
	ctx context.Context,
	v *model.Vacancy,
	skillIDs []int,
	requiredMap map[int]bool,
) error {
	v.Title = strings.TrimSpace(v.Title)
	if v.Title == "" {
		return ErrRequiredFields
	}

	if err := s.vacancies.Update(ctx, v); err != nil {
		return fmt.Errorf("update vacancy %d: %w", v.ID, err)
	}

	if err := s.vacancies.SetSkills(ctx, v.ID, skillIDs, requiredMap); err != nil {
		return fmt.Errorf("update vacancy skills: %w", err)
	}

	if s.admin != nil {
		var uid *int
		if v.RecruiterID != nil {
			uid = v.RecruiterID
		}
		details := fmt.Sprintf(`{"title":"%s","status":"%s"}`, v.Title, v.Status)
		_ = s.admin.LogAction(ctx, "vacancy", &v.ID, "vacancy_updated", uid, details)
	}

	return nil
}

func (s *VacancyService) Claim(ctx context.Context, vacancyID, recruiterID, userID int) error {
	if err := s.vacancies.AssignRecruiter(ctx, vacancyID, recruiterID); err != nil {
		return fmt.Errorf("claim vacancy %d: %w", vacancyID, err)
	}
	if s.admin != nil {
		uid := userID
		_ = s.admin.LogAction(ctx, "vacancy", &vacancyID, "vacancy_claimed", &uid, fmt.Sprintf(`{"recruiter_id":%d}`, recruiterID))
	}
	return nil
}

func (s *VacancyService) Publish(ctx context.Context, vacancyID, recruiterID, userID int) error {
	if err := s.vacancies.Publish(ctx, vacancyID, recruiterID); err != nil {
		return fmt.Errorf("publish vacancy %d: %w", vacancyID, err)
	}
	if s.admin != nil {
		uid := userID
		_ = s.admin.LogAction(ctx, "vacancy", &vacancyID, "vacancy_published", &uid, fmt.Sprintf(`{"recruiter_id":%d}`, recruiterID))
	}
	return nil
}

func (s *VacancyService) CloseVacancy(ctx context.Context, vacancyID, closedByUserID int) error {
	if err := s.admin.CloseVacancy(ctx, vacancyID, closedByUserID); err != nil {
		return fmt.Errorf("close vacancy %d: %w", vacancyID, err)
	}
	if s.admin != nil {
		var uid *int
		if closedByUserID > 0 {
			uid = &closedByUserID
		}
		details := `{"reason":"Закрыта"}`
		_ = s.admin.LogAction(ctx, "vacancy", &vacancyID, "vacancy_closed", uid, details)
	}
	return nil
}
