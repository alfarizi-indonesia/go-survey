package repository

import (
	"database/sql"
	"fmt"

	"survei-bi/internal/model"
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) GetByIdAuthUsers(id string) (model.AuthUser, error) {
	var user model.AuthUser

	query := `SELECT 
		user_id, 
		user_name, 
		full_name, 
		COALESCE(email, ''), 
		COALESCE(created_at, ''), 
		COALESCE(created_by, ''), 
		COALESCE(updated_at, ''), 
		COALESCE(updated_by, '') 
	FROM auth_users 
	WHERE user_id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&user.UserID,
		&user.UserName,
		&user.FullName,
		&user.Email,
		&user.CreatedAt,
		&user.CreatedBy,
		&user.UpdatedAt,
		&user.UpdatedBy,
	)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR GetByIdAuthUsers | id: %q | err: %v\n", id, err)
	}

	fmt.Printf("INFO GetByIdAuthUsers | id: %q | found user: %+v\n", id, user)

	return user, nil
}

func (r *AuthRepository) GetAllAuthUsers() ([]model.AuthUser, error) {
	query := `SELECT 
		user_id, 
		user_name, 
		full_name, 
		COALESCE(email, ''), 
		COALESCE(created_at, ''), 
		COALESCE(created_by, ''), 
		COALESCE(updated_at, ''), 
		COALESCE(updated_by, '') 
	FROM auth_users`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR GetAllAuthUsers | query err: %w", err)
	}
	defer rows.Close()

	users := []model.AuthUser{}
	for rows.Next() {
		var user model.AuthUser
		err := rows.Scan(
			&user.UserID,
			&user.UserName,
			&user.FullName,
			&user.Email,
			&user.CreatedAt,
			&user.CreatedBy,
			&user.UpdatedAt,
			&user.UpdatedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR GetAllAuthUsers | scan err: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR GetAllAuthUsers | rows err: %w", err)
	}

	fmt.Printf("INFO GetAllAuthUsers | found %d user(s)\n", len(users))

	return users, nil
}
