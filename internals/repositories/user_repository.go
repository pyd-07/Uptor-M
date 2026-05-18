package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/utils"
)

func CreateUser(ctx context.Context, db *pgxpool.Pool, user *models.User) (string, error) {
	query := `
		INSERT INTO users (name, email, password)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	var id string
	err := db.QueryRow(ctx, query, user.Name, user.Email, user.Password).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

func GetUserByEmail(ctx context.Context, db *pgxpool.Pool, email string) (string, *models.User, error) {
	query := `
		SELECT id, name, email, password
		FROM users
		WHERE email = $1
	`
	var user models.User
	var id string
	err := db.QueryRow(ctx, query, email).Scan(&id, &user.Name, &user.Email, &user.Password)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil, errors.New("USER_NOT_FOUND")
		}
		return "", nil, err
	}
	
	return id, &user, nil
}

func DeleteUserByEmailAndPassword(ctx context.Context, db *pgxpool.Pool, credentials *models.DeleteUserRequest) error {
	var user *models.User
	_, user, err := GetUserByEmail(ctx, db, credentials.Email)
	if err != nil {
		return err
	}
	
	if !utils.ComparePasswordHash(user.Password, credentials.Password) {
		return errors.New("INVALID_CREDENTIALS")
	}
	query := `
		DELETE FROM users
		WHERE email = $1
	`
	_, err = db.Exec(ctx, query, user.Email)
	if err != nil {
		return err
	}
	return nil
}
