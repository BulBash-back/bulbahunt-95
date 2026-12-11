package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"recruitment-agency/internal/model"
)

// ─── ResumeRepository ─────────────────────────────────────

type ResumeRepository struct {
	db *pgxpool.Pool
}

func NewResumeRepository(db *pgxpool.Pool) *ResumeRepository {
	return &ResumeRepository{db: db}
}

func (r *ResumeRepository) ListByCandidate(ctx context.Context, candidateID int) ([]*model.Resume, error) {
	rows, err := r.db.Query(ctx,
		`SELECT res.id, res.candidate_id, res.specialty_id, COALESCE(sp.name,'') AS specialty_name,
		        res.title, res.file_path, res.file_name, res.file_format,
		        res.file_size_bytes, res.is_public, res.experience_years,
		        COALESCE(res.summary,''), res.created_at, res.updated_at,
		        CONCAT(c.first_name,' ',c.last_name) AS candidate_name
		 FROM resumes res
		 JOIN candidates c ON c.id = res.candidate_id
		 LEFT JOIN specialties sp ON sp.id = res.specialty_id
		 WHERE res.candidate_id = $1
		 ORDER BY res.created_at DESC`,
		candidateID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanMany(rows)
}

type ResumeFilter struct {
	SpecialtyID     int
	Search          string
	ExperienceYears int
	SortBy          string
}

// ListPublic — публичные резюме для рекрутера (с фильтрацией).
func (r *ResumeRepository) ListPublic(ctx context.Context, f ResumeFilter) ([]*model.Resume, error) {
	q := `SELECT res.id, res.candidate_id, res.specialty_id, COALESCE(sp.name,'') AS specialty_name,
	             res.title, res.file_path, res.file_name, res.file_format,
	             res.file_size_bytes, res.is_public, res.experience_years,
	             COALESCE(res.summary,''), res.created_at, res.updated_at,
	             CONCAT(c.first_name,' ',c.last_name) AS candidate_name
	      FROM resumes res
	      JOIN candidates c ON c.id = res.candidate_id
	      LEFT JOIN specialties sp ON sp.id = res.specialty_id
	      WHERE res.is_public = TRUE`

	args := []any{}
	i := 1

	if f.SpecialtyID > 0 {
		q += fmt.Sprintf(" AND res.specialty_id = $%d", i)
		args = append(args, f.SpecialtyID)
		i++
	}
	if f.Search != "" {
		q += fmt.Sprintf(" AND (res.title ILIKE $%d OR res.summary ILIKE $%d)", i, i)
		args = append(args, "%"+f.Search+"%")
		i++
	}
	if f.ExperienceYears > 0 {
		q += fmt.Sprintf(" AND res.experience_years >= $%d", i)
		args = append(args, f.ExperienceYears)
		i++
	}

	switch f.SortBy {
	case "date_asc":
		q += " ORDER BY res.created_at ASC"
	case "exp_desc":
		q += " ORDER BY res.experience_years DESC, res.created_at DESC"
	case "exp_asc":
		q += " ORDER BY res.experience_years ASC, res.created_at DESC"
	case "title_asc":
		q += " ORDER BY res.title ASC"
	default:
		q += " ORDER BY res.created_at DESC"
	}

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanMany(rows)
}

func (r *ResumeRepository) GetByID(ctx context.Context, id int) (*model.Resume, error) {
	row := r.db.QueryRow(ctx,
		`SELECT res.id, res.candidate_id, res.specialty_id, COALESCE(sp.name,'') AS specialty_name,
		        res.title, res.file_path, res.file_name, res.file_format,
		        res.file_size_bytes, res.is_public, res.experience_years,
		        COALESCE(res.summary,''), res.created_at, res.updated_at,
		        CONCAT(c.first_name,' ',c.last_name) AS candidate_name
		 FROM resumes res
		 JOIN candidates c ON c.id = res.candidate_id
		 LEFT JOIN specialties sp ON sp.id = res.specialty_id
		 WHERE res.id = $1`,
		id,
	)

	var res model.Resume
	err := row.Scan(
		&res.ID, &res.CandidateID, &res.SpecialtyID, &res.SpecialtyName,
		&res.Title, &res.FilePath, &res.FileName, &res.FileFormat,
		&res.FileSizeBytes, &res.IsPublic, &res.ExperienceYears,
		&res.Summary, &res.CreatedAt, &res.UpdatedAt, &res.CandidateName,
	)
	if err != nil {
		return nil, err
	}
	skills, _ := r.GetResumeSkills(ctx, res.ID)
	res.Skills = skills
	return &res, nil
}

func (r *ResumeRepository) SetResumeSkills(ctx context.Context, resumeID int, skills map[int]string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `DELETE FROM resume_skills WHERE resume_id = $1`, resumeID)
	if err != nil {
		return err
	}

	for skillID, level := range skills {
		if level != "junior" && level != "mid" && level != "senior" {
			level = "mid"
		}
		_, err = tx.Exec(ctx,
			`INSERT INTO resume_skills (resume_id, skill_id, level) VALUES ($1, $2, $3)
			 ON CONFLICT (resume_id, skill_id) DO UPDATE SET level = EXCLUDED.level`,
			resumeID, skillID, level,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *ResumeRepository) GetResumeSkills(ctx context.Context, resumeID int) ([]model.Skill, error) {
	rows, err := r.db.Query(ctx,
		`SELECT s.id, s.name, s.category, rs.level
		 FROM resume_skills rs
		 JOIN skills s ON s.id = rs.skill_id
		 WHERE rs.resume_id = $1
		 ORDER BY s.category, s.name`,
		resumeID,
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

func (r *ResumeRepository) Create(ctx context.Context, res *model.Resume) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO resumes (candidate_id, specialty_id, title, file_path, file_name,
		                      file_format, file_size_bytes, is_public, experience_years, summary)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		res.CandidateID, res.SpecialtyID, res.Title, res.FilePath, res.FileName,
		res.FileFormat, res.FileSizeBytes, res.IsPublic, res.ExperienceYears, res.Summary,
	).Scan(&id)
	return id, err
}

func (r *ResumeRepository) Update(ctx context.Context, res *model.Resume) error {
	_, err := r.db.Exec(ctx,
		`UPDATE resumes SET specialty_id=$1, title=$2, is_public=$3,
		 experience_years=$4, summary=$5 WHERE id=$6`,
		res.SpecialtyID, res.Title, res.IsPublic, res.ExperienceYears, res.Summary, res.ID,
	)
	return err
}

func (r *ResumeRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM resumes WHERE id = $1`, id)
	return err
}

func (r *ResumeRepository) scanMany(rows interface{ Next() bool; Scan(...any) error; Close() }) ([]*model.Resume, error) {
	defer rows.Close()
	var resumes []*model.Resume
	for rows.Next() {
		var res model.Resume
		if err := rows.Scan(
			&res.ID, &res.CandidateID, &res.SpecialtyID, &res.SpecialtyName,
			&res.Title, &res.FilePath, &res.FileName, &res.FileFormat,
			&res.FileSizeBytes, &res.IsPublic, &res.ExperienceYears,
			&res.Summary, &res.CreatedAt, &res.UpdatedAt, &res.CandidateName,
		); err != nil {
			return nil, err
		}
		resumes = append(resumes, &res)
	}
	for i := range resumes {
		skills, _ := r.GetResumeSkills(context.Background(), resumes[i].ID)
		resumes[i].Skills = skills
	}
	return resumes, nil
}
