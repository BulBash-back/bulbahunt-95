package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"recruitment-agency/internal/model"
)

// ─── AdminRepository ──────────────────────────────────────

type AdminRepository struct {
	db *pgxpool.Pool
}

func NewAdminRepository(db *pgxpool.Pool) *AdminRepository {
	return &AdminRepository{db: db}
}

func (r *AdminRepository) GetDashboardStats(ctx context.Context) (*model.DashboardStats, error) {
	row := r.db.QueryRow(ctx, `SELECT * FROM vw_dashboard_stats`)
	var s model.DashboardStats
	err := row.Scan(&s.OpenVacancies, &s.ActiveCandidates, &s.HiresThisMonth, &s.PublicResumes)
	return &s, err
}

func (r *AdminRepository) GetRecruiterKPIs(ctx context.Context) ([]*model.RecruiterKPI, error) {
	rows, err := r.db.Query(ctx, `SELECT recruiter_id, recruiter_name, total_vacancies, closed_vacancies, COALESCE(avg_days_to_close, 0), total_hires FROM vw_recruiter_kpi ORDER BY closed_vacancies DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var kpis []*model.RecruiterKPI
	for rows.Next() {
		var k model.RecruiterKPI
		if err := rows.Scan(&k.RecruiterID, &k.RecruiterName, &k.TotalVacancies,
			&k.ClosedVacancies, &k.AvgDaysToClose, &k.TotalHires); err != nil {
			return nil, err
		}
		kpis = append(kpis, &k)
	}
	return kpis, nil
}

func (r *AdminRepository) GetAuditLog(ctx context.Context, limit int) ([]*model.AuditLog, error) {
	rows, err := r.db.Query(ctx,
		`SELECT al.id, al.entity_type, al.entity_id, al.action,
		        al.performed_by, COALESCE(u.email,'система') AS user_email,
		        al.performed_at, COALESCE(al.details::text,'{}') AS details
		 FROM audit_log al
		 LEFT JOIN users u ON u.id = al.performed_by
		 ORDER BY al.performed_at DESC
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*model.AuditLog
	for rows.Next() {
		var l model.AuditLog
		if err := rows.Scan(&l.ID, &l.EntityType, &l.EntityID, &l.Action,
			&l.PerformedBy, &l.UserEmail, &l.PerformedAt, &l.Details); err != nil {
			return nil, err
		}
		logs = append(logs, &l)
	}
	return logs, nil
}

func (r *AdminRepository) ListSkills(ctx context.Context) ([]model.Skill, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, name, category FROM skills ORDER BY category, name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var skills []model.Skill
	for rows.Next() {
		var s model.Skill
		if err := rows.Scan(&s.ID, &s.Name, &s.Category); err != nil {
			return nil, err
		}
		skills = append(skills, s)
	}
	return skills, nil
}

func (r *AdminRepository) CreateSkill(ctx context.Context, name, category string) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO skills (name, category) VALUES ($1, $2) RETURNING id`,
		name, category,
	).Scan(&id)
	return id, err
}

func (r *AdminRepository) DeleteSkill(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM skills WHERE id = $1`, id)
	return err
}

func (r *AdminRepository) ListSpecialties(ctx context.Context) ([]model.Specialty, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name FROM specialties ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var specs []model.Specialty
	for rows.Next() {
		var s model.Specialty
		if err := rows.Scan(&s.ID, &s.Name); err != nil {
			return nil, err
		}
		specs = append(specs, s)
	}
	return specs, nil
}

func (r *AdminRepository) CreateSpecialty(ctx context.Context, name string) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO specialties (name) VALUES ($1) RETURNING id`, name,
	).Scan(&id)
	return id, err
}

func (r *AdminRepository) CloseVacancy(ctx context.Context, vacancyID, userID int) error {
	_, err := r.db.Exec(ctx,
		`CALL close_vacancy($1, $2, 'Закрыта администратором')`,
		vacancyID, userID,
	)
	return err
}

func (r *AdminRepository) LogAction(ctx context.Context, entityType string, entityID *int, action string, performedBy *int, details string) error {
	if details == "" {
		details = "{}"
	}
	_, err := r.db.Exec(ctx,
		`INSERT INTO audit_log (entity_type, entity_id, action, performed_by, details, performed_at)
		 VALUES ($1, $2, $3, $4, $5::jsonb, NOW())`,
		entityType, entityID, action, performedBy, details,
	)
	return err
}

func (r *AdminRepository) ListRecruiters(ctx context.Context) ([]*model.Recruiter, error) {
	rows, err := r.db.Query(ctx,
		`SELECT rec.id, rec.user_id, rec.full_name, COALESCE(rec.phone,''),
		        rec.created_at, rec.updated_at, u.email
		 FROM recruiters rec
		 JOIN users u ON u.id = rec.user_id
		 WHERE u.is_active = TRUE
		 ORDER BY rec.full_name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recruiters []*model.Recruiter
	for rows.Next() {
		var rec model.Recruiter
		if err := rows.Scan(&rec.ID, &rec.UserID, &rec.FullName, &rec.Phone,
			&rec.CreatedAt, &rec.UpdatedAt, &rec.Email); err != nil {
			return nil, err
		}
		recruiters = append(recruiters, &rec)
	}
	return recruiters, nil
}

func (r *AdminRepository) SetResumePublic(ctx context.Context, resumeID int, isPublic bool) error {
	_, err := r.db.Exec(ctx,
		`UPDATE resumes SET is_public = $1 WHERE id = $2`,
		isPublic, resumeID,
	)
	return err
}
