package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"recruitment-agency/internal/model"
)

// ─── CandidateRepository ─────────────────────────────────

type CandidateRepository struct {
	db *pgxpool.Pool
}

func NewCandidateRepository(db *pgxpool.Pool) *CandidateRepository {
	return &CandidateRepository{db: db}
}

func (r *CandidateRepository) GetByUserID(ctx context.Context, userID int) (*model.Candidate, error) {
	row := r.db.QueryRow(ctx,
		`SELECT c.id, c.user_id, c.first_name, c.last_name, COALESCE(c.phone,''),
		        COALESCE(c.telegram,''), COALESCE(c.avatar_url,'/static/avatars/avatar_1.svg'),
		        COALESCE(c.location,''), c.desired_salary, c.status, c.created_at, c.updated_at,
		        u.email
		 FROM candidates c
		 JOIN users u ON u.id = c.user_id
		 WHERE c.user_id = $1`,
		userID,
	)
	var c model.Candidate
	err := row.Scan(&c.ID, &c.UserID, &c.FirstName, &c.LastName, &c.Phone,
		&c.Telegram, &c.AvatarURL,
		&c.Location, &c.DesiredSalary, &c.Status, &c.CreatedAt, &c.UpdatedAt, &c.Email)
	if err != nil {
		return nil, err
	}
	if c.AvatarURL == "" || c.AvatarURL == "/static/avatars/avatar_1.png" {
		c.AvatarURL = "/static/avatars/avatar_1.svg"
	}
	return &c, nil
}

func (r *CandidateRepository) GetByID(ctx context.Context, id int) (*model.Candidate, error) {
	row := r.db.QueryRow(ctx,
		`SELECT c.id, c.user_id, c.first_name, c.last_name, COALESCE(c.phone,''),
		        COALESCE(c.telegram,''), COALESCE(c.avatar_url,'/static/avatars/avatar_1.svg'),
		        COALESCE(c.location,''), c.desired_salary, c.status, c.created_at, c.updated_at,
		        u.email
		 FROM candidates c
		 JOIN users u ON u.id = c.user_id
		 WHERE c.id = $1`,
		id,
	)
	var c model.Candidate
	err := row.Scan(&c.ID, &c.UserID, &c.FirstName, &c.LastName, &c.Phone,
		&c.Telegram, &c.AvatarURL,
		&c.Location, &c.DesiredSalary, &c.Status, &c.CreatedAt, &c.UpdatedAt, &c.Email)
	if err != nil {
		return nil, err
	}
	if c.AvatarURL == "" || c.AvatarURL == "/static/avatars/avatar_1.png" {
		c.AvatarURL = "/static/avatars/avatar_1.svg"
	}
	return &c, nil
}

func (r *CandidateRepository) Create(ctx context.Context, c *model.Candidate) (int, error) {
	var id int
	if c.AvatarURL == "" {
		c.AvatarURL = "/static/avatars/avatar_1.svg"
	}
	err := r.db.QueryRow(ctx,
		`INSERT INTO candidates (user_id, first_name, last_name, phone, telegram, avatar_url, location, desired_salary, status)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'active') RETURNING id`,
		c.UserID, c.FirstName, c.LastName, c.Phone, c.Telegram, c.AvatarURL, c.Location, c.DesiredSalary,
	).Scan(&id)
	return id, err
}

func (r *CandidateRepository) Update(ctx context.Context, c *model.Candidate) error {
	if c.AvatarURL == "" {
		c.AvatarURL = "/static/avatars/avatar_1.svg"
	}
	_, err := r.db.Exec(ctx,
		`UPDATE candidates SET first_name=$1, last_name=$2, phone=$3, telegram=$4, avatar_url=$5,
		 location=$6, status=$7 WHERE id=$8`,
		c.FirstName, c.LastName, c.Phone, c.Telegram, c.AvatarURL, c.Location, c.Status, c.ID,
	)
	return err
}

func (r *CandidateRepository) GetSkills(ctx context.Context, candidateID int) ([]model.Skill, error) {
	rows, err := r.db.Query(ctx,
		`SELECT s.id, s.name, s.category, cs.level
		 FROM candidate_skills cs
		 JOIN skills s ON s.id = cs.skill_id
		 WHERE cs.candidate_id = $1
		 ORDER BY s.category, s.name`,
		candidateID,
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

func (r *CandidateRepository) SetSkill(ctx context.Context, candidateID, skillID int, level string) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO candidate_skills (candidate_id, skill_id, level)
		 VALUES ($1,$2,$3)
		 ON CONFLICT (candidate_id, skill_id) DO UPDATE SET level = EXCLUDED.level`,
		candidateID, skillID, level,
	)
	return err
}

func (r *CandidateRepository) RemoveSkill(ctx context.Context, candidateID, skillID int) error {
	_, err := r.db.Exec(ctx,
		`DELETE FROM candidate_skills WHERE candidate_id=$1 AND skill_id=$2`,
		candidateID, skillID,
	)
	return err
}
