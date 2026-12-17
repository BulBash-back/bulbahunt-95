package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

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

// ─── JSON Export / Import ─────────────────────────────────

type VacancyJSON struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	CompanyName string   `json:"company_name,omitempty"`
	EmployerID  int      `json:"employer_id,omitempty"`
	Specialty   string   `json:"specialty,omitempty"`
	SalaryMin   *int     `json:"salary_min,omitempty"`
	SalaryMax   *int     `json:"salary_max,omitempty"`
	Location    string   `json:"location,omitempty"`
	WorkFormat  string   `json:"work_format"`
	Status      string   `json:"status"`
	Skills      []string `json:"skills,omitempty"`
}

type VacancyJSONBundle struct {
	ExportedAt string        `json:"exported_at"`
	Source     string        `json:"source"`
	Count      int           `json:"count"`
	Vacancies  []VacancyJSON `json:"vacancies"`
}

func (s *VacancyService) ExportJSON(ctx context.Context, filter repository.VacancyFilter, source string) ([]byte, error) {
	vacancies, err := s.vacancies.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list vacancies for export: %w", err)
	}

	items := make([]VacancyJSON, 0, len(vacancies))
	for _, v := range vacancies {
		skills, _ := s.vacancies.GetSkills(ctx, v.ID)
		skillNames := make([]string, 0, len(skills))
		for _, sk := range skills {
			skillNames = append(skillNames, sk.Name)
		}
		items = append(items, VacancyJSON{
			Title:       v.Title,
			Description: v.Description,
			CompanyName: v.CompanyName,
			EmployerID:  v.EmployerID,
			Specialty:   v.SpecialtyName,
			SalaryMin:   v.SalaryMin,
			SalaryMax:   v.SalaryMax,
			Location:    v.Location,
			WorkFormat:  v.WorkFormat,
			Status:      v.Status,
			Skills:      skillNames,
		})
	}

	bundle := VacancyJSONBundle{
		ExportedAt: time.Now().Format(time.RFC3339),
		Source:     source,
		Count:      len(items),
		Vacancies:  items,
	}
	return json.MarshalIndent(bundle, "", "  ")
}

func (s *VacancyService) ImportJSON(ctx context.Context, rawJSON []byte, recruiterID *int, userID int) (int, error) {
	trimmed := bytes.TrimSpace(rawJSON)
	if len(trimmed) == 0 {
		return 0, fmt.Errorf("пустой JSON файл")
	}

	var items []VacancyJSON
	if trimmed[0] == '[' {
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return 0, fmt.Errorf("ошибка разбора JSON-массива: %w", err)
		}
	} else {
		var bundle VacancyJSONBundle
		if err := json.Unmarshal(trimmed, &bundle); err != nil {
			return 0, fmt.Errorf("ошибка разбора JSON: %w", err)
		}
		items = bundle.Vacancies
	}

	if len(items) == 0 {
		return 0, fmt.Errorf("в JSON не найдено ни одной вакансии")
	}

	imported := 0
	for idx, item := range items {
		title := strings.TrimSpace(item.Title)
		if title == "" {
			return imported, fmt.Errorf("вакансия #%d не содержит поля title", idx+1)
		}

		empID, err := s.vacancies.ResolveEmployerID(ctx, item.EmployerID, item.CompanyName)
		if err != nil {
			return imported, fmt.Errorf("не найден работодатель для %q: %w", title, err)
		}

		specID, err := s.vacancies.ResolveSpecialtyID(ctx, item.Specialty)
		if err != nil {
			return imported, fmt.Errorf("ошибка специализации для %q: %w", title, err)
		}

		workFormat := strings.ToLower(strings.TrimSpace(item.WorkFormat))
		if workFormat != "office" && workFormat != "remote" && workFormat != "hybrid" {
			workFormat = "remote"
		}

		status := strings.ToLower(strings.TrimSpace(item.Status))
		if status != "draft" && status != "open" && status != "in_progress" && status != "closed" {
			status = "draft"
		}

		var skillIDs []int
		reqMap := map[int]bool{}
		for _, skName := range item.Skills {
			skName = strings.TrimSpace(skName)
			if skName == "" {
				continue
			}
			skID, err := s.vacancies.ResolveSkillID(ctx, skName)
			if err != nil {
				return imported, fmt.Errorf("ошибка навыка %q: %w", skName, err)
			}
			if !reqMap[skID] {
				skillIDs = append(skillIDs, skID)
				reqMap[skID] = true
			}
		}

		v := &model.Vacancy{
			EmployerID:  empID,
			RecruiterID: recruiterID,
			SpecialtyID: specID,
			Title:       title,
			Description: item.Description,
			SalaryMin:   item.SalaryMin,
			SalaryMax:   item.SalaryMax,
			Location:    item.Location,
			WorkFormat:  workFormat,
			Status:      status,
		}

		if _, err := s.Create(ctx, v, skillIDs, reqMap); err != nil {
			return imported, fmt.Errorf("создание %q: %w", title, err)
		}
		imported++
	}

	if s.admin != nil {
		uid := userID
		_ = s.admin.LogAction(ctx, "vacancy", nil, "vacancies_imported_json", &uid, fmt.Sprintf(`{"imported":%d}`, imported))
	}

	return imported, nil
}
