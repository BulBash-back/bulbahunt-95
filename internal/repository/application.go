package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"recruitment-agency/internal/model"
)

// ─── ApplicationRepository ───────────────────────────────

type ApplicationRepository struct {
	db *pgxpool.Pool
}

func NewApplicationRepository(db *pgxpool.Pool) *ApplicationRepository {
	return &ApplicationRepository{db: db}
}

func (r *ApplicationRepository) GetByID(ctx context.Context, id int) (*model.Application, error) {
	row := r.db.QueryRow(ctx,
		`SELECT a.id, a.vacancy_id, a.candidate_id, a.resume_id,
		        a.source, a.stage, COALESCE(a.rejection_reason,''), COALESCE(a.recruiter_note,''),
		        a.created_at, a.updated_at,
		        v.title, CONCAT(c.first_name,' ',c.last_name),
		        e.company_name, COALESCE(rec.full_name,''),
		        v.salary_min, v.salary_max, v.work_format,
		        (SELECT scheduled_at FROM interviews i
		         WHERE i.application_id = a.id AND i.result='pending'
		         ORDER BY scheduled_at LIMIT 1) AS next_interview_at
		 FROM applications a
		 JOIN vacancies v ON v.id = a.vacancy_id
		 JOIN candidates c ON c.id = a.candidate_id
		 JOIN employers e ON e.id = v.employer_id
		 LEFT JOIN recruiters rec ON rec.id = v.recruiter_id
		 WHERE a.id = $1`,
		id,
	)

	var a model.Application
	if err := row.Scan(
		&a.ID, &a.VacancyID, &a.CandidateID, &a.ResumeID,
		&a.Source, &a.Stage, &a.RejectionReason, &a.RecruiterNote,
		&a.CreatedAt, &a.UpdatedAt,
		&a.VacancyTitle, &a.CandidateName, &a.CompanyName, &a.RecruiterName,
		&a.SalaryMin, &a.SalaryMax, &a.WorkFormat, &a.NextInterviewAt,
	); err != nil {
		return nil, err
	}
	a.FillStageLabel()
	return &a, nil
}

func (r *ApplicationRepository) ListByCandidate(ctx context.Context, candidateID int) ([]*model.Application, error) {
	return r.list(ctx, "a.candidate_id = $1", candidateID)
}

func (r *ApplicationRepository) ListByVacancy(ctx context.Context, vacancyID int) ([]*model.Application, error) {
	return r.list(ctx, "a.vacancy_id = $1", vacancyID)
}

func (r *ApplicationRepository) ListByRecruiter(ctx context.Context, recruiterID int) ([]*model.Application, error) {
	return r.list(ctx, "v.recruiter_id = $1", recruiterID)
}

func (r *ApplicationRepository) ListByEmployer(ctx context.Context, employerID int) ([]*model.Application, error) {
	return r.list(ctx, "e.id = $1", employerID)
}

func (r *ApplicationRepository) list(ctx context.Context, where string, arg any) ([]*model.Application, error) {
	q := fmt.Sprintf(`
		SELECT a.id, a.vacancy_id, a.candidate_id, a.resume_id,
		       a.source, a.stage, COALESCE(a.rejection_reason,''), COALESCE(a.recruiter_note,''),
		       a.created_at, a.updated_at,
		       v.title, CONCAT(c.first_name,' ',c.last_name),
		       e.company_name, COALESCE(rec.full_name,''),
		       v.salary_min, v.salary_max, v.work_format,
		       (SELECT scheduled_at FROM interviews i
		        WHERE i.application_id = a.id AND i.result='pending'
		        ORDER BY scheduled_at LIMIT 1) AS next_interview_at
		FROM applications a
		JOIN vacancies v ON v.id = a.vacancy_id
		JOIN candidates c ON c.id = a.candidate_id
		JOIN employers e ON e.id = v.employer_id
		LEFT JOIN recruiters rec ON rec.id = v.recruiter_id
		WHERE %s
		ORDER BY a.updated_at DESC`, where)

	rows, err := r.db.Query(ctx, q, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []*model.Application
	for rows.Next() {
		var a model.Application
		if err := rows.Scan(
			&a.ID, &a.VacancyID, &a.CandidateID, &a.ResumeID,
			&a.Source, &a.Stage, &a.RejectionReason, &a.RecruiterNote,
			&a.CreatedAt, &a.UpdatedAt,
			&a.VacancyTitle, &a.CandidateName, &a.CompanyName, &a.RecruiterName,
			&a.SalaryMin, &a.SalaryMax, &a.WorkFormat, &a.NextInterviewAt,
		); err != nil {
			return nil, err
		}
		a.FillStageLabel()
		apps = append(apps, &a)
	}
	return apps, nil
}

func (r *ApplicationRepository) Create(ctx context.Context, a *model.Application) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO applications (vacancy_id, candidate_id, resume_id, source, stage)
		 VALUES ($1,$2,$3,$4,'new') RETURNING id`,
		a.VacancyID, a.CandidateID, a.ResumeID, a.Source,
	).Scan(&id)
	return id, err
}

// AdvanceStage вызывает хранимую процедуру перехода на следующий этап.
func (r *ApplicationRepository) AdvanceStage(ctx context.Context, appID int, newStage string, changedBy int, comment string) error {
	_, err := r.db.Exec(ctx,
		`CALL advance_application_stage($1, $2, $3, $4)`,
		appID, newStage, changedBy, comment,
	)
	return err
}

func (r *ApplicationRepository) UpdateNote(ctx context.Context, appID int, note string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE applications SET recruiter_note = $1 WHERE id = $2`,
		note, appID,
	)
	return err
}

func (r *ApplicationRepository) GetHistory(ctx context.Context, appID int) ([]*model.ApplicationHistory, error) {
	rows, err := r.db.Query(ctx,
		`SELECT ah.id, ah.application_id, COALESCE(ah.old_stage,''), ah.new_stage,
		        ah.changed_by, COALESCE(u.email,'система'), ah.changed_at, COALESCE(ah.comment,'')
		 FROM application_history ah
		 LEFT JOIN users u ON u.id = ah.changed_by
		 WHERE ah.application_id = $1
		 ORDER BY ah.changed_at`,
		appID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []*model.ApplicationHistory
	for rows.Next() {
		var h model.ApplicationHistory
		if err := rows.Scan(
			&h.ID, &h.ApplicationID, &h.OldStage, &h.NewStage,
			&h.ChangedBy, &h.ChangedByName, &h.ChangedAt, &h.Comment,
		); err != nil {
			return nil, err
		}
		history = append(history, &h)
	}
	return history, nil
}

func (r *ApplicationRepository) Exists(ctx context.Context, vacancyID, candidateID int) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM applications WHERE vacancy_id=$1 AND candidate_id=$2)`,
		vacancyID, candidateID,
	).Scan(&exists)
	return exists, err
}
