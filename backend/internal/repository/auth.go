package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 08.12.2026
/// Updated Desc : Update internal package import path from survei-bi to go-survey
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add audit_logs trailing record insertion for Create, Update, Delete, and Amend in AuthRepository
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey/internal/model"
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) getByIdIncludeDeleted(id string) (model.AuthUser, error) {
	var user model.AuthUser

	query := `SELECT 
		user_id, 
		user_name, 
		full_name, 
		COALESCE(email, ''), 
		COALESCE(created_at, ''), 
		COALESCE(created_by, ''), 
		COALESCE(updated_at, ''), 
		COALESCE(updated_by, ''), 
		COALESCE(deleted_at, ''), 
		COALESCE(deleted_by, ''), 
		COALESCE(is_deleted, 0) 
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
		&user.DeletedAt,
		&user.DeletedBy,
		&user.IsDeleted,
	)
	if err != nil {
		return model.AuthUser{}, err
	}

	return user, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Include soft-delete columns (deleted_at, deleted_by, is_deleted) in GetByIdAuthUsers query
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Rename GetByIdAuthUsers to ViewByIdAuthUsers
func (r *AuthRepository) ViewByIdAuthUsers(id string) (model.AuthUser, error) {
	var user model.AuthUser

	query := `SELECT 
		user_id, 
		user_name, 
		full_name, 
		COALESCE(email, ''), 
		COALESCE(created_at, ''), 
		COALESCE(created_by, ''), 
		COALESCE(updated_at, ''), 
		COALESCE(updated_by, ''), 
		COALESCE(deleted_at, ''), 
		COALESCE(deleted_by, ''), 
		COALESCE(is_deleted, 0) 
	FROM auth_users 
	WHERE user_id = $1
	AND COALESCE(is_deleted, 0) = 0`

	err := r.db.QueryRow(query, id).Scan(
		&user.UserID,
		&user.UserName,
		&user.FullName,
		&user.Email,
		&user.CreatedAt,
		&user.CreatedBy,
		&user.UpdatedAt,
		&user.UpdatedBy,
		&user.DeletedAt,
		&user.DeletedBy,
		&user.IsDeleted,
	)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR ViewByIdAuthUsers | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdAuthUsers | id: %q | found user: %+v\n", id, user)

	return user, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Include soft-delete columns (deleted_at, deleted_by, is_deleted) in GetAllAuthUsers query
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Rename GetAllAuthUsers to ViewAllAuthUsers
func (r *AuthRepository) ViewAllAuthUsers() ([]model.AuthUser, error) {
	query := `SELECT 
		user_id, 
		user_name, 
		full_name, 
		COALESCE(email, ''), 
		COALESCE(created_at, ''), 
		COALESCE(created_by, ''), 
		COALESCE(updated_at, ''), 
		COALESCE(updated_by, ''), 
		COALESCE(deleted_at, ''), 
		COALESCE(deleted_by, ''), 
		COALESCE(is_deleted, 0) 
	FROM auth_users
	WHERE COALESCE(is_deleted, 0) = 0`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllAuthUsers | query err: %w", err)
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
			&user.DeletedAt,
			&user.DeletedBy,
			&user.IsDeleted,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllAuthUsers | scan err: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllAuthUsers | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllAuthUsers | found %d user(s)\n", len(users))

	return users, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Add InsertAuthUsers method to insert AuthUser into auth_users table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Rename InsertAuthUsers to CreateAuthUsers
func (r *AuthRepository) CreateAuthUsers(user model.AuthUser) (model.AuthUser, error) {
	if user.UserID == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(user_id), 0) + 1 FROM auth_users").Scan(&user.UserID)
		if err != nil {
			return model.AuthUser{}, fmt.Errorf("ERROR CreateAuthUsers | next id err: %w", err)
		}
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if user.CreatedAt == "" {
		user.CreatedAt = now
	}
	if user.UpdatedAt == "" {
		user.UpdatedAt = now
	}
	user.IsDeleted = 0

	query := `INSERT INTO auth_users (
		user_id,
		user_name,
		full_name,
		email,
		created_at,
		created_by,
		updated_at,
		updated_by,
		deleted_at,
		deleted_by,
		is_deleted
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	_, err := r.db.Exec(
		query,
		user.UserID,
		user.UserName,
		user.FullName,
		user.Email,
		user.CreatedAt,
		user.CreatedBy,
		user.UpdatedAt,
		user.UpdatedBy,
		user.DeletedAt,
		user.DeletedBy,
		user.IsDeleted,
	)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR CreateAuthUsers | user_id: %d | err: %w", user.UserID, err)
	}

	if err := insertAuditTrail(r.db, "auth_users", user.UserID, AuditActionCreate, "", nil, user, coalesceActor(user.CreatedBy, user.UpdatedBy)); err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR CreateAuthUsers | user_id: %d | audit err: %w", user.UserID, err)
	}

	fmt.Printf("INFO CreateAuthUsers | inserted user: %+v\n", user)

	return user, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Add UpdateByIdAuthUsers method to update AuthUser by id in auth_users table
func (r *AuthRepository) UpdateByIdAuthUsers(id string, user model.AuthUser) (model.AuthUser, error) {
	oldUser, err := r.ViewByIdAuthUsers(id)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR UpdateByIdAuthUsers | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if user.UpdatedAt == "" {
		user.UpdatedAt = now
	}

	query := `UPDATE auth_users
	SET user_name = $1,
		full_name = $2,
		email = $3,
		updated_at = $4,
		updated_by = $5
	WHERE user_id = $6 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		user.UserName,
		user.FullName,
		user.Email,
		user.UpdatedAt,
		user.UpdatedBy,
		id,
	)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR UpdateByIdAuthUsers | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR UpdateByIdAuthUsers | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.AuthUser{}, fmt.Errorf("ERROR UpdateByIdAuthUsers | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedUser, err := r.ViewByIdAuthUsers(id)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR UpdateByIdAuthUsers | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "auth_users", updatedUser.UserID, AuditActionUpdate, "", oldUser, updatedUser, coalesceActor(updatedUser.UpdatedBy, user.UpdatedBy)); err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR UpdateByIdAuthUsers | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdAuthUsers | id: %q | updated user: %+v\n", id, updatedUser)

	return updatedUser, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Add DeleteByIdAuthUsers method to soft-delete AuthUser by id in auth_users table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Fetch soft-deleted row via getByIdIncludeDeleted so DeleteByIdAuthUsers returns the soft-deleted user
func (r *AuthRepository) DeleteByIdAuthUsers(id string, user model.AuthUser) (model.AuthUser, error) {
	oldUser, err := r.ViewByIdAuthUsers(id)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR DeleteByIdAuthUsers | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	updatedAt := user.UpdatedAt
	if updatedAt == "" {
		updatedAt = now
	}
	deletedAt := user.DeletedAt
	if deletedAt == "" {
		deletedAt = updatedAt
	}
	updatedBy := user.UpdatedBy
	if updatedBy == "" {
		updatedBy = user.DeletedBy
	}
	deletedBy := user.DeletedBy
	if deletedBy == "" {
		deletedBy = updatedBy
	}

	query := `UPDATE auth_users
	SET updated_at = $1,
		updated_by = $2,
		deleted_at = $3,
		deleted_by = $4,
		is_deleted = 1
	WHERE user_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		updatedAt,
		updatedBy,
		deletedAt,
		deletedBy,
		id,
	)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR DeleteByIdAuthUsers | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR DeleteByIdAuthUsers | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.AuthUser{}, fmt.Errorf("ERROR DeleteByIdAuthUsers | id: %q | err: %w", id, sql.ErrNoRows)
	}

	deletedUser, err := r.getByIdIncludeDeleted(id)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR DeleteByIdAuthUsers | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "auth_users", deletedUser.UserID, AuditActionDelete, "", oldUser, deletedUser, coalesceActor(deletedUser.UpdatedBy, deletedUser.DeletedBy)); err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR DeleteByIdAuthUsers | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdAuthUsers | id: %q | soft-deleted user: %+v\n", id, deletedUser)

	return deletedUser, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add AmendByIdAuthUsers method to amend AuthUser by id in auth_users table
func (r *AuthRepository) AmendByIdAuthUsers(id string, user model.AuthUser) (model.AuthUser, error) {
	oldUser, err := r.ViewByIdAuthUsers(id)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR AmendByIdAuthUsers | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if user.UpdatedAt == "" {
		user.UpdatedAt = now
	}

	query := `UPDATE auth_users
	SET user_name = $1,
		full_name = $2,
		email = $3,
		updated_at = $4,
		updated_by = $5
	WHERE user_id = $6 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		user.UserName,
		user.FullName,
		user.Email,
		user.UpdatedAt,
		user.UpdatedBy,
		id,
	)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR AmendByIdAuthUsers | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR AmendByIdAuthUsers | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.AuthUser{}, fmt.Errorf("ERROR AmendByIdAuthUsers | id: %q | err: %w", id, sql.ErrNoRows)
	}

	amendedUser, err := r.ViewByIdAuthUsers(id)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR AmendByIdAuthUsers | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "auth_users", amendedUser.UserID, AuditActionAmend, "", oldUser, amendedUser, coalesceActor(amendedUser.UpdatedBy, user.UpdatedBy)); err != nil {
		return model.AuthUser{}, fmt.Errorf("ERROR AmendByIdAuthUsers | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO AmendByIdAuthUsers | id: %q | updated user: %+v\n", id, amendedUser)

	return amendedUser, nil
}
