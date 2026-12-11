package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"recruitment-agency/internal/model"
)

// ─── UserRepository ───────────────────────────────────────

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	row := r.db.QueryRow(ctx,
		`SELECT u.id, u.email, u.password_hash, u.role_id, ro.name AS role_name,
		        u.is_active, u.created_at, u.updated_at
		 FROM users u
		 JOIN roles ro ON ro.id = u.role_id
		 WHERE u.email = $1`,
		email,
	)
	var u model.User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.RoleID, &u.RoleName,
		&u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int) (*model.User, error) {
	row := r.db.QueryRow(ctx,
		`SELECT u.id, u.email, u.password_hash, u.role_id, ro.name AS role_name,
		        u.is_active, u.created_at, u.updated_at
		 FROM users u
		 JOIN roles ro ON ro.id = u.role_id
		 WHERE u.id = $1`,
		id,
	)
	var u model.User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.RoleID, &u.RoleName,
		&u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Create(ctx context.Context, email, passwordHash string, roleID int) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, role_id)
		 VALUES ($1, $2, $3) RETURNING id`,
		email, passwordHash, roleID,
	).Scan(&id)
	return id, err
}

func (r *UserRepository) ListAll(ctx context.Context) ([]*model.User, error) {
	rows, err := r.db.Query(ctx,
		`SELECT u.id, u.email, u.password_hash, u.role_id, ro.name AS role_name,
		        u.is_active, u.created_at, u.updated_at
		 FROM users u
		 JOIN roles ro ON ro.id = u.role_id
		 ORDER BY u.created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.RoleID, &u.RoleName,
			&u.IsActive, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, &u)
	}
	return users, nil
}

func (r *UserRepository) SetActive(ctx context.Context, userID int, active bool) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET is_active = $1 WHERE id = $2`,
		active, userID,
	)
	return err
}

func (r *UserRepository) UpdatePassword(ctx context.Context, userID int, hash string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET password_hash = $1 WHERE id = $2`,
		hash, userID,
	)
	return err
}

func (r *UserRepository) GetRoleIDByName(ctx context.Context, roleName string) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`SELECT id FROM roles WHERE name = $1`, roleName,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("role %q not found: %w", roleName, err)
	}
	return id, nil
}

func (r *UserRepository) GetEmployerIDByUserID(ctx context.Context, userID int) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, `SELECT id FROM employers WHERE user_id = $1`, userID).Scan(&id)
	return id, err
}

func (r *UserRepository) GetRecruiterIDByUserID(ctx context.Context, userID int) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, `SELECT id FROM recruiters WHERE user_id = $1`, userID).Scan(&id)
	return id, err
}

func (r *UserRepository) CreateEmployer(ctx context.Context, e *model.Employer) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO employers (user_id, company_name, inn, website, description, contact_person, contact_phone)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		e.UserID, e.CompanyName, e.INN, e.Website, e.Description, e.ContactPerson, e.ContactPhone,
	).Scan(&id)
	return id, err
}
