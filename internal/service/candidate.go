package service

import (
	"context"
	"fmt"
	"strings"

	"recruitment-agency/internal/model"
	"recruitment-agency/internal/repository"
)

type CandidateService struct {
	candidates   *repository.CandidateRepository
	vacancies    *repository.VacancyRepository
	applications *repository.ApplicationRepository
	resumes      *repository.ResumeRepository
	admin        *repository.AdminRepository
}

func NewCandidateService(
	candidates *repository.CandidateRepository,
	vacancies *repository.VacancyRepository,
	applications *repository.ApplicationRepository,
	resumes *repository.ResumeRepository,
	admin *repository.AdminRepository,
) *CandidateService {
	return &CandidateService{
		candidates:   candidates,
		vacancies:    vacancies,
		applications: applications,
		resumes:      resumes,
		admin:        admin,
	}
}

func (s *CandidateService) GetProfileByUserID(ctx context.Context, userID int) (*model.Candidate, error) {
	cand, err := s.candidates.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get candidate profile by user %d: %w", userID, err)
	}
	return cand, nil
}

func (s *CandidateService) GetByID(ctx context.Context, id int) (*model.Candidate, error) {
	cand, err := s.candidates.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get candidate %d: %w", id, err)
	}
	return cand, nil
}

func (s *CandidateService) UpdateProfile(ctx context.Context, cand *model.Candidate) error {
	cand.FirstName = strings.TrimSpace(cand.FirstName)
	cand.LastName = strings.TrimSpace(cand.LastName)
	if cand.FirstName == "" || cand.LastName == "" {
		return ErrRequiredFields
	}

	if err := s.candidates.Update(ctx, cand); err != nil {
		return fmt.Errorf("update candidate %d: %w", cand.ID, err)
	}
	return nil
}

func (s *CandidateService) GetSkills(ctx context.Context, candidateID int) ([]model.Skill, error) {
	skills, err := s.candidates.GetSkills(ctx, candidateID)
	if err != nil {
		return nil, fmt.Errorf("get skills for candidate %d: %w", candidateID, err)
	}
	return skills, nil
}

func (s *CandidateService) AddSkill(ctx context.Context, candidateID, skillID int, level string) error {
	if skillID <= 0 {
		return ErrRequiredFields
	}
	if level != "junior" && level != "mid" && level != "senior" {
		level = "junior"
	}
	if err := s.candidates.SetSkill(ctx, candidateID, skillID, level); err != nil {
		return fmt.Errorf("set skill %d for candidate %d: %w", skillID, candidateID, err)
	}
	return nil
}

func (s *CandidateService) RemoveSkill(ctx context.Context, candidateID, skillID int) error {
	if err := s.candidates.RemoveSkill(ctx, candidateID, skillID); err != nil {
		return fmt.Errorf("remove skill %d for candidate %d: %w", skillID, candidateID, err)
	}
	return nil
}

func (s *CandidateService) ListVacancies(ctx context.Context, candidateID int, f repository.VacancyFilter, sortBy string) ([]*model.Vacancy, error) {
	vacancies, err := s.vacancies.ListForCandidate(ctx, candidateID, f, sortBy)
	if err != nil {
		return nil, fmt.Errorf("list vacancies for candidate %d: %w", candidateID, err)
	}
	return vacancies, nil
}

func (s *CandidateService) ListVacanciesWithMatch(ctx context.Context, candidateID int) ([]*model.Vacancy, error) {
	return s.ListVacancies(ctx, candidateID, repository.VacancyFilter{}, "match")
}

func (s *CandidateService) Apply(ctx context.Context, candidateID, vacancyID int, resumeID *int) error {
	exists, err := s.applications.Exists(ctx, vacancyID, candidateID)
	if err != nil {
		return fmt.Errorf("check application exists: %w", err)
	}
	if exists {
		return fmt.Errorf("вы уже подали заявку на эту вакансию")
	}

	// Если указано резюме, проверяем, что оно принадлежит кандидату
	if resumeID != nil && *resumeID > 0 {
		res, err := s.resumes.GetByID(ctx, *resumeID)
		if err != nil {
			return fmt.Errorf("get resume %d: %w", *resumeID, err)
		}
		if res.CandidateID != candidateID {
			return ErrAccessDenied
		}
	}

	app := &model.Application{
		VacancyID:   vacancyID,
		CandidateID: candidateID,
		ResumeID:    resumeID,
		Source:      "self_apply",
	}

	appID, err := s.applications.Create(ctx, app)
	if err != nil {
		return fmt.Errorf("create application: %w", err)
	}

	if s.admin != nil {
		cand, _ := s.candidates.GetByID(ctx, candidateID)
		var uid *int
		if cand != nil {
			uid = &cand.UserID
		}
		details := fmt.Sprintf(`{"vacancy_id":%d,"candidate_id":%d,"source":"self_apply"}`, vacancyID, candidateID)
		_ = s.admin.LogAction(ctx, "application", &appID, "application_created", uid, details)
	}

	return nil
}

func (s *CandidateService) ListApplications(ctx context.Context, candidateID int) ([]*model.Application, error) {
	apps, err := s.applications.ListByCandidate(ctx, candidateID)
	if err != nil {
		return nil, fmt.Errorf("list applications for candidate %d: %w", candidateID, err)
	}
	return apps, nil
}

func (s *CandidateService) GetApplicationDetail(ctx context.Context, candidateID, appID int) (*model.Application, []*model.ApplicationHistory, error) {
	app, err := s.applications.GetByID(ctx, appID)
	if err != nil {
		return nil, nil, fmt.Errorf("get application %d: %w", appID, err)
	}
	if app.CandidateID != candidateID {
		return nil, nil, ErrAccessDenied
	}

	history, err := s.applications.GetHistory(ctx, appID)
	if err != nil {
		return nil, nil, fmt.Errorf("get application history %d: %w", appID, err)
	}

	return app, history, nil
}
