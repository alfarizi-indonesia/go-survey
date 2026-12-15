package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create ResponsesRepository for CRUD, soft-delete, and amend operations on responses table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add audit_logs trailing record insertion for Create, Update, Delete, and Amend in ResponsesRepository
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey/internal/model"
)

type ResponsesRepository struct {
	db *sql.DB
}

func NewResponsesRepository(db *sql.DB) *ResponsesRepository {
	return &ResponsesRepository{db: db}
}

func (r *ResponsesRepository) getByIdIncludeDeleted(id string) (model.Response, error) {
	var item model.Response

	query := `SELECT
		respon_id,
		respondent_id,
		question_id,
		COALESCE(answer, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM responses
	WHERE respon_id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&item.ResponID,
		&item.RespondentID,
		&item.QuestionID,
		&item.Answer,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
		&item.IsDeleted,
	)
	if err != nil {
		return model.Response{}, err
	}

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewByIdResponses method to query active Response by respon_id
func (r *ResponsesRepository) ViewByIdResponses(id string) (model.Response, error) {
	var item model.Response

	query := `SELECT
		respon_id,
		respondent_id,
		question_id,
		COALESCE(answer, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM responses
	WHERE respon_id = $1
	AND COALESCE(is_deleted, 0) = 0`

	err := r.db.QueryRow(query, id).Scan(
		&item.ResponID,
		&item.RespondentID,
		&item.QuestionID,
		&item.Answer,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
		&item.IsDeleted,
	)
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR ViewByIdResponses | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdResponses | id: %q | found response: %+v\n", id, item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewAllResponses method to query all active Responses
func (r *ResponsesRepository) ViewAllResponses() ([]model.Response, error) {
	query := `SELECT
		respon_id,
		respondent_id,
		question_id,
		COALESCE(answer, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM responses
	WHERE COALESCE(is_deleted, 0) = 0`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllResponses | query err: %w", err)
	}
	defer rows.Close()

	items := []model.Response{}
	for rows.Next() {
		var item model.Response
		err := rows.Scan(
			&item.ResponID,
			&item.RespondentID,
			&item.QuestionID,
			&item.Answer,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
			&item.DeletedAt,
			&item.DeletedBy,
			&item.IsDeleted,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllResponses | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllResponses | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllResponses | found %d response(s)\n", len(items))

	return items, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add CreateResponses method to insert Response into responses table
func (r *ResponsesRepository) CreateResponses(item model.Response) (model.Response, error) {
	if item.ResponID == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(respon_id), 0) + 1 FROM responses").Scan(&item.ResponID)
		if err != nil {
			return model.Response{}, fmt.Errorf("ERROR CreateResponses | next id err: %w", err)
		}
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.CreatedAt == "" {
		item.CreatedAt = now
	}
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}
	item.IsDeleted = 0

	query := `INSERT INTO responses (
		respon_id,
		respondent_id,
		question_id,
		answer,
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
		item.ResponID,
		item.RespondentID,
		item.QuestionID,
		item.Answer,
		item.CreatedAt,
		item.CreatedBy,
		item.UpdatedAt,
		item.UpdatedBy,
		item.DeletedAt,
		item.DeletedBy,
		item.IsDeleted,
	)
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR CreateResponses | respon_id: %d | err: %w", item.ResponID, err)
	}

	if err := insertAuditTrail(r.db, "responses", item.ResponID, AuditActionCreate, "", nil, item, coalesceActor(item.CreatedBy, item.UpdatedBy)); err != nil {
		return model.Response{}, fmt.Errorf("ERROR CreateResponses | respon_id: %d | audit err: %w", item.ResponID, err)
	}

	fmt.Printf("INFO CreateResponses | created response: %+v\n", item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add UpdateByIdResponses method to update Response by id in responses table
func (r *ResponsesRepository) UpdateByIdResponses(id string, item model.Response) (model.Response, error) {
	oldItem, err := r.ViewByIdResponses(id)
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR UpdateByIdResponses | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE responses
	SET respondent_id = $1,
		question_id = $2,
		answer = $3,
		updated_at = $4,
		updated_by = $5
	WHERE respon_id = $6 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.RespondentID,
		item.QuestionID,
		item.Answer,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR UpdateByIdResponses | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR UpdateByIdResponses | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Response{}, fmt.Errorf("ERROR UpdateByIdResponses | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdResponses(id)
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR UpdateByIdResponses | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "responses", updatedItem.ResponID, AuditActionUpdate, "", oldItem, updatedItem, coalesceActor(updatedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Response{}, fmt.Errorf("ERROR UpdateByIdResponses | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdResponses | id: %q | updated response: %+v\n", id, updatedItem)

	return updatedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add DeleteByIdResponses method to soft-delete Response by id in responses table
func (r *ResponsesRepository) DeleteByIdResponses(id string, item model.Response) (model.Response, error) {
	oldItem, err := r.ViewByIdResponses(id)
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR DeleteByIdResponses | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	updatedAt := item.UpdatedAt
	if updatedAt == "" {
		updatedAt = now
	}
	deletedAt := item.DeletedAt
	if deletedAt == "" {
		deletedAt = updatedAt
	}
	updatedBy := item.UpdatedBy
	if updatedBy == "" {
		updatedBy = item.DeletedBy
	}
	deletedBy := item.DeletedBy
	if deletedBy == "" {
		deletedBy = updatedBy
	}

	query := `UPDATE responses
	SET updated_at = $1,
		updated_by = $2,
		deleted_at = $3,
		deleted_by = $4,
		is_deleted = 1
	WHERE respon_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		updatedAt,
		updatedBy,
		deletedAt,
		deletedBy,
		id,
	)
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR DeleteByIdResponses | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR DeleteByIdResponses | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Response{}, fmt.Errorf("ERROR DeleteByIdResponses | id: %q | err: %w", id, sql.ErrNoRows)
	}

	deletedItem, err := r.getByIdIncludeDeleted(id)
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR DeleteByIdResponses | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "responses", deletedItem.ResponID, AuditActionDelete, "", oldItem, deletedItem, coalesceActor(deletedItem.UpdatedBy, deletedItem.DeletedBy)); err != nil {
		return model.Response{}, fmt.Errorf("ERROR DeleteByIdResponses | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdResponses | id: %q | soft-deleted response: %+v\n", id, deletedItem)

	return deletedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add AmendByIdResponses method to amend Response by id in responses table
func (r *ResponsesRepository) AmendByIdResponses(id string, item model.Response) (model.Response, error) {
	oldItem, err := r.ViewByIdResponses(id)
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR AmendByIdResponses | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE responses
	SET respondent_id = $1,
		question_id = $2,
		answer = $3,
		updated_at = $4,
		updated_by = $5
	WHERE respon_id = $6 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.RespondentID,
		item.QuestionID,
		item.Answer,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR AmendByIdResponses | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR AmendByIdResponses | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Response{}, fmt.Errorf("ERROR AmendByIdResponses | id: %q | err: %w", id, sql.ErrNoRows)
	}

	amendedItem, err := r.ViewByIdResponses(id)
	if err != nil {
		return model.Response{}, fmt.Errorf("ERROR AmendByIdResponses | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "responses", amendedItem.ResponID, AuditActionAmend, "", oldItem, amendedItem, coalesceActor(amendedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Response{}, fmt.Errorf("ERROR AmendByIdResponses | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO AmendByIdResponses | id: %q | amended response: %+v\n", id, amendedItem)

	return amendedItem, nil
}
