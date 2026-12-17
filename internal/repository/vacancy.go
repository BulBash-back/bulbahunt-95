package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"recruitment-agency/internal/model"
)

// ─── VacancyRepository ────────────────────────────────────

type VacancyRepository struct {
	db *pgxpool.Pool
}

func NewVacancyRepository(db *pgxpool.Pool) *VacancyRepository {
	return &VacancyRepository{db: db}
}

type VacancyFilter struct {
	Status            string
	SpecialtyID       int
	EmployerID        int
	RecruiterID       int
	Search            string // поиск по title
	WorkFormat        string
	Unassigned        bool // recruiter_id IS NULL
	IncludeUnassigned bool // recruiter_id = $recruiter_id OR recruiter_id IS NULL
}

func (r *VacancyRepository) List(ctx context.Context, f VacancyFilter) ([]*model.Vacancy, error) {
	q := `SELECT v.id, v.employer_id, v.recruiter_id, v.specialty_id,
	             v.title, v.description, v.salary_min, v.salary_max,
	             v.location, v.work_format, v.status,
	             v.created_at, v.updated_at, v.closed_at,
	             e.company_name,
	             COALESCE(rec.full_name, '') AS recruiter_name,
	             COALESCE(sp.name, '') AS specialty_name
	      FROM vacancies v
	      JOIN employers e ON e.id = v.employer_id
	      LEFT JOIN recruiters rec ON rec.id = v.recruiter_id
	      LEFT JOIN specialties sp ON sp.id = v.specialty_id
	      WHERE 1=1`

	args := []any{}
	i := 1

	if f.Status != "" {
		q += fmt.Sprintf(" AND v.status = $%d", i)
		args = append(args, f.Status)
		i++
	}
	if f.SpecialtyID > 0 {
		q += fmt.Sprintf(" AND v.specialty_id = $%d", i)
		args = append(args, f.SpecialtyID)
		i++
	}
	if f.EmployerID > 0 {
		q += fmt.Sprintf(" AND v.employer_id = $%d", i)
		args = append(args, f.EmployerID)
		i++
	}
	if f.Unassigned {
		q += " AND v.recruiter_id IS NULL"
	} else if f.IncludeUnassigned && f.RecruiterID > 0 {
		q += fmt.Sprintf(" AND (v.recruiter_id = $%d OR v.recruiter_id IS NULL OR v.status = 'draft')", i)
		args = append(args, f.RecruiterID)
		i++
	} else if f.RecruiterID > 0 {
		q += fmt.Sprintf(" AND v.recruiter_id = $%d", i)
		args = append(args, f.RecruiterID)
		i++
	}
	if f.Search != "" {
		q += fmt.Sprintf(" AND v.title ILIKE $%d", i)
		args = append(args, "%"+f.Search+"%")
		i++
	}

	q += " ORDER BY v.created_at DESC"
	_ = i

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vacancies []*model.Vacancy
	for rows.Next() {
		var v model.Vacancy
		if err := rows.Scan(
			&v.ID, &v.EmployerID, &v.RecruiterID, &v.SpecialtyID,
			&v.Title, &v.Description, &v.SalaryMin, &v.SalaryMax,
			&v.Location, &v.WorkFormat, &v.Status,
			&v.CreatedAt, &v.UpdatedAt, &v.ClosedAt,
			&v.CompanyName, &v.RecruiterName, &v.SpecialtyName,
		); err != nil {
			return nil, err
		}
		vacancies = append(vacancies, &v)
	}
	return vacancies, nil
}

func (r *VacancyRepository) GetByID(ctx context.Context, id int) (*model.Vacancy, error) {
	row := r.db.QueryRow(ctx,
		`SELECT v.id, v.employer_id, v.recruiter_id, v.specialty_id,
		        v.title, v.description, v.salary_min, v.salary_max,
		        v.location, v.work_format, v.status,
		        v.created_at, v.updated_at, v.closed_at,
		        e.company_name,
		        COALESCE(rec.full_name, '') AS recruiter_name,
		        COALESCE(sp.name, '') AS specialty_name
		 FROM vacancies v
		 JOIN employers e ON e.id = v.employer_id
		 LEFT JOIN recruiters rec ON rec.id = v.recruiter_id
		 LEFT JOIN specialties sp ON sp.id = v.specialty_id
		 WHERE v.id = $1`,
		id,
	)

	var v model.Vacancy
	err := row.Scan(
		&v.ID, &v.EmployerID, &v.RecruiterID, &v.SpecialtyID,
		&v.Title, &v.Description, &v.SalaryMin, &v.SalaryMax,
		&v.Location, &v.WorkFormat, &v.Status,
		&v.CreatedAt, &v.UpdatedAt, &v.ClosedAt,
		&v.CompanyName, &v.RecruiterName, &v.SpecialtyName,
	)
	if err != nil {
		return nil, err
	}

	// Загружаем навыки вакансии
	v.Skills, err = r.GetSkills(ctx, id)
	return &v, err
}

func (r *VacancyRepository) GetSkills(ctx context.Context, vacancyID int) ([]model.Skill, error) {
	rows, err := r.db.Query(ctx,
		`SELECT s.id, s.name, s.category,
		        CASE WHEN vs.is_required THEN 'required' ELSE 'optional' END AS level
		 FROM vacancy_skills vs
		 JOIN skills s ON s.id = vs.skill_id
		 WHERE vs.vacancy_id = $1
		 ORDER BY vs.is_required DESC, s.name`,
		vacancyID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var skills []model.Skill
	for rows.Next() {
		var s model.Skill
		if err := rows.Scan(&s.ID, &s.Name, &s.Category, &s.Level); err != nil {
			return nil, err
		}
		skills = append(skills, s)
	}
	return skills, nil
}

func (r *VacancyRepository) Create(ctx context.Context, v *model.Vacancy) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO vacancies (employer_id, recruiter_id, specialty_id, title, description,
		                        salary_min, salary_max, location, work_format, status)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		v.EmployerID, v.RecruiterID, v.SpecialtyID, v.Title, v.Description,
		v.SalaryMin, v.SalaryMax, v.Location, v.WorkFormat, v.Status,
	).Scan(&id)
	return id, err
}

func (r *VacancyRepository) Update(ctx context.Context, v *model.Vacancy) error {
	_, err := r.db.Exec(ctx,
		`UPDATE vacancies SET recruiter_id=$1, specialty_id=$2, title=$3, description=$4,
		 salary_min=$5, salary_max=$6, location=$7, work_format=$8, status=$9
		 WHERE id=$10`,
		v.RecruiterID, v.SpecialtyID, v.Title, v.Description,
		v.SalaryMin, v.SalaryMax, v.Location, v.WorkFormat, v.Status, v.ID,
	)
	return err
}

func (r *VacancyRepository) AssignRecruiter(ctx context.Context, vacancyID, recruiterID int) error {
	_, err := r.db.Exec(ctx,
		`UPDATE vacancies SET recruiter_id = $1 WHERE id = $2`,
		recruiterID, vacancyID,
	)
	return err
}

func (r *VacancyRepository) Publish(ctx context.Context, vacancyID, recruiterID int) error {
	_, err := r.db.Exec(ctx,
		`UPDATE vacancies SET status = 'open', recruiter_id = COALESCE(recruiter_id, $1) WHERE id = $2`,
		recruiterID, vacancyID,
	)
	return err
}

func (r *VacancyRepository) SetSkills(ctx context.Context, vacancyID int, skillIDs []int, requiredIDs map[int]bool) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `DELETE FROM vacancy_skills WHERE vacancy_id = $1`, vacancyID)
	if err != nil {
		return err
	}

	if len(skillIDs) > 0 {
		vals := make([]string, 0, len(skillIDs))
		args := []any{vacancyID}
		for i, sid := range skillIDs {
			vals = append(vals, fmt.Sprintf("($1, $%d, $%d)", i*2+2, i*2+3))
			args = append(args, sid, requiredIDs[sid])
		}
		_, err = tx.Exec(ctx,
			`INSERT INTO vacancy_skills (vacancy_id, skill_id, is_required) VALUES `+strings.Join(vals, ","),
			args...,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// ListForCandidate — список открытых вакансий с возможностью поиска, фильтрации и сортировки (по дате или по Match Score).
func (r *VacancyRepository) ListForCandidate(ctx context.Context, candidateID int, f VacancyFilter, sortBy string) ([]*model.Vacancy, error) {
	q := `SELECT v.id, v.employer_id, v.recruiter_id, v.specialty_id,
	             v.title, v.description, v.salary_min, v.salary_max,
	             v.location, v.work_format, v.status,
	             v.created_at, v.updated_at, v.closed_at,
	             e.company_name,
	             COALESCE(rec.full_name, '') AS recruiter_name,
	             COALESCE(sp.name, '') AS specialty_name,
	             COALESCE(ms.score, 0) AS match_score
	      FROM vacancies v
	      JOIN employers e ON e.id = v.employer_id
	      LEFT JOIN recruiters rec ON rec.id = v.recruiter_id
	      LEFT JOIN specialties sp ON sp.id = v.specialty_id
	      LEFT JOIN match_scores ms ON ms.vacancy_id = v.id AND ms.candidate_id = $1
	      WHERE v.status = 'open'`

	args := []any{candidateID}
	i := 2

	if f.SpecialtyID > 0 {
		q += fmt.Sprintf(" AND v.specialty_id = $%d", i)
		args = append(args, f.SpecialtyID)
		i++
	}
	if f.WorkFormat != "" {
		q += fmt.Sprintf(" AND v.work_format = $%d", i)
		args = append(args, f.WorkFormat)
		i++
	}
	if f.Search != "" {
		q += fmt.Sprintf(" AND (v.title ILIKE $%d OR v.description ILIKE $%d OR e.company_name ILIKE $%d)", i, i, i)
		args = append(args, "%"+f.Search+"%")
		i++
	}

	if sortBy == "match" {
		q += " ORDER BY match_score DESC, v.created_at DESC"
	} else {
		q += " ORDER BY v.created_at DESC"
	}

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vacancies []*model.Vacancy
	for rows.Next() {
		var v model.Vacancy
		if err := rows.Scan(
			&v.ID, &v.EmployerID, &v.RecruiterID, &v.SpecialtyID,
			&v.Title, &v.Description, &v.SalaryMin, &v.SalaryMax,
			&v.Location, &v.WorkFormat, &v.Status,
			&v.CreatedAt, &v.UpdatedAt, &v.ClosedAt,
			&v.CompanyName, &v.RecruiterName, &v.SpecialtyName, &v.MatchScore,
		); err != nil {
			return nil, err
		}
		vacancies = append(vacancies, &v)
	}
	return vacancies, nil
}

// ListWithMatchScore — список открытых вакансий с match score для конкретного кандидата.
func (r *VacancyRepository) ListWithMatchScore(ctx context.Context, candidateID int) ([]*model.Vacancy, error) {
	return r.ListForCandidate(ctx, candidateID, VacancyFilter{}, "match")
}

func (r *VacancyRepository) ResolveEmployerID(ctx context.Context, employerID int, companyName string) (int, error) {
	var id int
	if employerID > 0 {
		err := r.db.QueryRow(ctx, `SELECT id FROM employers WHERE id = $1`, employerID).Scan(&id)
		if err == nil {
			return id, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return 0, err
		}
	}
	if name := strings.TrimSpace(companyName); name != "" {
		err := r.db.QueryRow(ctx, `SELECT id FROM employers WHERE LOWER(company_name) = LOWER($1) LIMIT 1`, name).Scan(&id)
		if err == nil {
			return id, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return 0, err
		}
	}
	err := r.db.QueryRow(ctx, `SELECT id FROM employers ORDER BY id LIMIT 1`).Scan(&id)
	return id, err
}

func (r *VacancyRepository) ResolveSpecialtyID(ctx context.Context, name string) (*int, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, nil
	}
	var id int
	err := r.db.QueryRow(ctx, `SELECT id FROM specialties WHERE LOWER(name) = LOWER($1) LIMIT 1`, trimmed).Scan(&id)
	if err == nil {
		return &id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	err = r.db.QueryRow(ctx, `INSERT INTO specialties (name) VALUES ($1) ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, trimmed).Scan(&id)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (r *VacancyRepository) ResolveSkillID(ctx context.Context, name string) (int, error) {
	trimmed := strings.TrimSpace(name)
	var id int
	err := r.db.QueryRow(ctx, `SELECT id FROM skills WHERE LOWER(name) = LOWER($1) LIMIT 1`, trimmed).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	err = r.db.QueryRow(ctx, `INSERT INTO skills (name, category) VALUES ($1, 'other') ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, trimmed).Scan(&id)
	return id, err
}
