package service

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"recruitment-agency/internal/model"
	"recruitment-agency/internal/repository"
)

type ApplicationService struct {
	applications *repository.ApplicationRepository
	vacancies    *repository.VacancyRepository
	admin        *repository.AdminRepository
	db           *pgxpool.Pool
}

func NewApplicationService(
	applications *repository.ApplicationRepository,
	vacancies *repository.VacancyRepository,
	admin *repository.AdminRepository,
	db *pgxpool.Pool,
) *ApplicationService {
	return &ApplicationService{
		applications: applications,
		vacancies:    vacancies,
		admin:        admin,
		db:           db,
	}
}

func (s *ApplicationService) GetByID(ctx context.Context, id int) (*model.Application, error) {
	app, err := s.applications.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get application %d: %w", id, err)
	}
	return app, nil
}

func (s *ApplicationService) GetHistory(ctx context.Context, appID int) ([]*model.ApplicationHistory, error) {
	history, err := s.applications.GetHistory(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("get application history %d: %w", appID, err)
	}
	return history, nil
}

func (s *ApplicationService) ListByVacancy(ctx context.Context, vacancyID int) ([]*model.Application, error) {
	apps, err := s.applications.ListByVacancy(ctx, vacancyID)
	if err != nil {
		return nil, fmt.Errorf("list applications for vacancy %d: %w", vacancyID, err)
	}
	return apps, nil
}

func (s *ApplicationService) ListByEmployer(ctx context.Context, employerID int) ([]*model.Application, error) {
	apps, err := s.applications.ListByEmployer(ctx, employerID)
	if err != nil {
		return nil, fmt.Errorf("list applications for employer %d: %w", employerID, err)
	}
	return apps, nil
}

func (s *ApplicationService) ListByRecruiter(ctx context.Context, recruiterID int) ([]*model.Application, error) {
	apps, err := s.applications.ListByRecruiter(ctx, recruiterID)
	if err != nil {
		return nil, fmt.Errorf("list applications for recruiter %d: %w", recruiterID, err)
	}
	return apps, nil
}

// GetPipeline возвращает заявки, сгруппированные по этапам для конкретной вакансии (Канбан внутри вакансии)
func (s *ApplicationService) GetPipeline(ctx context.Context, vacancyID int) (map[string][]*model.Application, error) {
	apps, err := s.applications.ListByVacancy(ctx, vacancyID)
	if err != nil {
		return nil, fmt.Errorf("get pipeline for vacancy %d: %w", vacancyID, err)
	}

	pipeline := make(map[string][]*model.Application)
	for _, stage := range model.StageOrder {
		pipeline[stage] = []*model.Application{}
	}
	pipeline[model.StageRejected] = []*model.Application{}

	for _, a := range apps {
		pipeline[a.Stage] = append(pipeline[a.Stage], a)
	}

	return pipeline, nil
}

func (s *ApplicationService) AdvanceStage(ctx context.Context, appID int, newStage string, userID int, comment string) error {
	if newStage == "" {
		return fmt.Errorf("не указан этап воронки")
	}

	if err := s.applications.AdvanceStage(ctx, appID, newStage, userID, comment); err != nil {
		return fmt.Errorf("advance application %d to stage %s: %w", appID, newStage, err)
	}
	return nil
}

func (s *ApplicationService) Reject(ctx context.Context, appID int, userID int, reason string) error {
	if reason == "" {
		reason = "Кандидат не подошёл"
	}
	if err := s.applications.AdvanceStage(ctx, appID, model.StageRejected, userID, reason); err != nil {
		return fmt.Errorf("reject application %d: %w", appID, err)
	}
	return nil
}

func (s *ApplicationService) UpdateNote(ctx context.Context, appID int, note string) error {
	if err := s.applications.UpdateNote(ctx, appID, note); err != nil {
		return fmt.Errorf("update application note %d: %w", appID, err)
	}
	return nil
}

type ScheduleInterviewInput struct {
	ApplicationID int
	ScheduledAt   time.Time
	DurationMin   int
	Format        string
	LinkOrAddr    string
	RecruiterID   int
	UserID        int
}

func (s *ApplicationService) ScheduleInterview(ctx context.Context, in ScheduleInterviewInput) error {
	if in.ScheduledAt.Before(time.Now()) {
		return fmt.Errorf("время собеседования не может быть в прошлом")
	}
	if in.DurationMin <= 0 {
		in.DurationMin = 60
	}
	if in.Format == "" {
		in.Format = "online"
	}

	// Вставка сработает с триггером trg_before_interview_insert (проверка двойного бронирования)
	_, err := s.db.Exec(ctx,
		`INSERT INTO interviews (application_id, scheduled_at, duration_min, format, link_or_addr, created_by)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		in.ApplicationID, in.ScheduledAt, in.DurationMin, in.Format, in.LinkOrAddr, in.RecruiterID,
	)
	if err != nil {
		return fmt.Errorf("запись на собеседование: %w", err)
	}

	// Переводим кандидата на этап 'interview'
	_ = s.applications.AdvanceStage(ctx, in.ApplicationID, model.StageInterview, in.UserID, "Назначено собеседование")

	if s.admin != nil {
		uid := in.UserID
		details := fmt.Sprintf(`{"application_id":%d,"format":"%s","time":"%s"}`, in.ApplicationID, in.Format, in.ScheduledAt.Format("02.01.2006 15:04"))
		_ = s.admin.LogAction(ctx, "interview", &in.ApplicationID, "interview_scheduled", &uid, details)
	}

	return nil
}

func (s *ApplicationService) SubmitInterviewFeedback(ctx context.Context, interviewID int, result, feedback string) error {
	_, err := s.db.Exec(ctx,
		`UPDATE interviews SET result=$1, feedback=$2 WHERE id=$3`,
		result, feedback, interviewID,
	)
	if err != nil {
		return fmt.Errorf("update interview feedback %d: %w", interviewID, err)
	}

	if s.admin != nil {
		details := fmt.Sprintf(`{"result":"%s","feedback":"%s"}`, result, feedback)
		_ = s.admin.LogAction(ctx, "interview", &interviewID, "interview_feedback", nil, details)
	}

	return nil
}

func (s *ApplicationService) InviteCandidate(ctx context.Context, vacancyID, candidateID int, resumeID *int, recruiterUserID int) error {
	exists, err := s.applications.Exists(ctx, vacancyID, candidateID)
	if err != nil {
		return fmt.Errorf("check application exists: %w", err)
	}

	if !exists {
		app := &model.Application{
			VacancyID:   vacancyID,
			CandidateID: candidateID,
			ResumeID:    resumeID,
			Source:      "recruiter_invite",
		}
		appID, err := s.applications.Create(ctx, app)
		if err != nil {
			return fmt.Errorf("create invite application: %w", err)
		}
		_ = s.applications.AdvanceStage(ctx, appID, model.StageScreening, recruiterUserID, "Приглашён рекрутером")

		if s.admin != nil {
			uid := recruiterUserID
			details := fmt.Sprintf(`{"vacancy_id":%d,"candidate_id":%d,"source":"recruiter_invite"}`, vacancyID, candidateID)
			_ = s.admin.LogAction(ctx, "application", &appID, "candidate_invited", &uid, details)
		}
	}
	return nil
}
