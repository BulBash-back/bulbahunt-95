package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"recruitment-agency/internal/model"
)

// ─── SessionRepository ────────────────────────────────────

type SessionRepository struct {
	db *pgxpool.Pool
}

func NewSessionRepository(db *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(ctx context.Context, data *model.SessionData) (string, error) {
	token, err := generateToken()
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	_, err = r.db.Exec(ctx,
		`INSERT INTO sessions (token, user_id, expires_at)
		 VALUES ($1, $2, $3)`,
		token, data.UserID, time.Now().Add(24*time.Hour),
	)
	return token, err
}

func (r *SessionRepository) Get(ctx context.Context, token string) (*model.SessionData, error) {
	row := r.db.QueryRow(ctx,
		`SELECT u.id, u.email, ro.name AS role,
		        COALESCE(c.id, rec.id, e.id, 0) AS profile_id
		 FROM sessions s
		 JOIN users u    ON u.id = s.user_id
		 JOIN roles ro   ON ro.id = u.role_id
		 LEFT JOIN candidates c  ON c.user_id = u.id
		 LEFT JOIN recruiters rec ON rec.user_id = u.id
		 LEFT JOIN employers e   ON e.user_id = u.id
		 WHERE s.token = $1 AND s.expires_at > NOW() AND u.is_active = TRUE`,
		token,
	)

	var sd model.SessionData
	err := row.Scan(&sd.UserID, &sd.Email, &sd.Role, &sd.ProfileID)
	if err != nil {
		return nil, err
	}
	return &sd, nil
}

func (r *SessionRepository) Delete(ctx context.Context, token string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM sessions WHERE token = $1`, token)
	return err
}

func (r *SessionRepository) CleanExpired(ctx context.Context) error {
	_, err := r.db.Exec(ctx, `DELETE FROM sessions WHERE expires_at < NOW()`)
	return err
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
