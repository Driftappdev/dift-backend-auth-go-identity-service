package repository

import (
	"context"
	"database/sql"
	"fmt"

	repoport "dift_backend_auth_go/identity-service/internal/interface/repository"
	"dift_backend_auth_go/identity-service/internal/model"
)

type PostgresIdentityRepository struct {
	db          *sql.DB
	defaultRole string
}

func NewPostgresIdentityRepository(db *sql.DB, defaultRole string) repoport.IdentityRepository {
	return &PostgresIdentityRepository{db: db, defaultRole: defaultRole}
}

func (r *PostgresIdentityRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var u model.User
	err := r.db.QueryRowContext(ctx, `SELECT id, name, email, COALESCE(phone,''), password FROM users WHERE email = $1`, email).
		Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &u.Password)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PostgresIdentityRepository) CreateEmailUser(ctx context.Context, name, email, password string) (*model.User, error) {
	var u model.User
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO users(name, email, password)
		VALUES($1, $2, $3)
		RETURNING id, name, email, COALESCE(phone,'')
	`, name, email, password).Scan(&u.ID, &u.Name, &u.Email, &u.Phone)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PostgresIdentityRepository) GetUserRoles(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT r.name
		FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1
	`, userID)
	if err != nil {
		if r.defaultRole == "" {
			return nil, err
		}
		return []string{r.defaultRole}, nil
	}
	defer rows.Close()

	roles := make([]string, 0)
	for rows.Next() {
		var name string
		if scanErr := rows.Scan(&name); scanErr != nil {
			return nil, scanErr
		}
		roles = append(roles, name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(roles) == 0 {
		if r.defaultRole == "" {
			return []string{}, nil
		}
		return []string{r.defaultRole}, nil
	}
	return roles, nil
}

func (r *PostgresIdentityRepository) Ping(ctx context.Context) error {
	if err := r.db.PingContext(ctx); err != nil {
		return fmt.Errorf("identity repository ping failed: %w", err)
	}
	return nil
}
