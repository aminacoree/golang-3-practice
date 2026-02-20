package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"practice-3/internal/apperrors"
	"practice-3/internal/repository/_postgres"
	"practice-3/pkg/modules"
)

type Repository struct {
	db               *_postgres.Dialect
	executionTimeout time.Duration
}

func NewUserRepository(db *_postgres.Dialect) *Repository {
	return &Repository{
		db:               db,
		executionTimeout: time.Second * 5,
	}
}

func (r *Repository) GetUsers() ([]modules.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.executionTimeout)
	defer cancel()

	var users []modules.User
	err := r.db.DB.SelectContext(ctx, &users, `
		SELECT id, name, email, age, city
		FROM users
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *Repository) GetUserByID(id int) (*modules.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.executionTimeout)
	defer cancel()

	var user modules.User
	err := r.db.DB.GetContext(ctx, &user, `
		SELECT id, name, email, age, city
		FROM users
		WHERE id = $1
	`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: id=%d", apperrors.ErrUserNotFound, id)
		}
		return nil, err
	}

	return &user, nil
}

func (r *Repository) CreateUser(user modules.CreateUserRequest) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.executionTimeout)
	defer cancel()

	if strings.TrimSpace(user.Name) == "" {
		return 0, errors.New("name is required")
	}
	if strings.TrimSpace(user.Email) == "" {
		return 0, errors.New("email is required")
	}
	if user.Age < 0 {
		return 0, errors.New("age must be greater or equal to 0")
	}
	if strings.TrimSpace(user.City) == "" {
		return 0, errors.New("city is required")
	}

	var id int
	err := r.db.DB.QueryRowxContext(ctx, `
		INSERT INTO users (name, email, age, city)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, user.Name, user.Email, user.Age, user.City).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *Repository) UpdateUser(id int, user modules.UpdateUserRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), r.executionTimeout)
	defer cancel()

	if strings.TrimSpace(user.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(user.Email) == "" {
		return errors.New("email is required")
	}
	if user.Age < 0 {
		return errors.New("age must be greater or equal to 0")
	}
	if strings.TrimSpace(user.City) == "" {
		return errors.New("city is required")
	}

	result, err := r.db.DB.ExecContext(ctx, `
		UPDATE users
		SET name = $2,
			email = $3,
			age = $4,
			city = $5
		WHERE id = $1
	`, id, user.Name, user.Email, user.Age, user.City)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: id=%d", apperrors.ErrUserNotFound, id)
	}

	return nil
}

func (r *Repository) DeleteUser(id int) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.executionTimeout)
	defer cancel()

	result, err := r.db.DB.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	if rowsAffected == 0 {
		return 0, fmt.Errorf("%w: id=%d", apperrors.ErrUserNotFound, id)
	}

	return rowsAffected, nil
}
