package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create QuestionsRepository for CRUD, soft-delete, and amend operations on questions table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add audit_logs trailing record insertion for Create, Update, Delete, and Amend in QuestionsRepository
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey/internal/model"
)

type QuestionsRepository struct {
	db *sql.DB
}

func NewQuestionsRepository(db *sql.DB) *QuestionsRepository {
	return &QuestionsRepository{db: db}
}

func scanQuestionRow(scanner interface{ Scan(dest ...any) error }) (model.Question, error) {
	var item model.Question
	var commodityID sql.NullInt64
	var expenseID sql.NullInt64

	err := scanner.Scan(
		&item.QuestionID,
		&item.QuestionnaireID,
		&item.Question,
		&commodityID,
		&expenseID,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
		&item.IsDeleted,
	)
	if err != nil {
		return model.Question{}, err
	}
	if commodityID.Valid {
		v := int(commodityID.Int64)
		item.CommodityID = &v
	}
	if expenseID.Valid {
		v := int(expenseID.Int64)
		item.ExpenseID = &v
	}

	return item, nil
}

func (r *QuestionsRepository) getByIdIncludeDeleted(id string) (model.Question, error) {
	query := `SELECT
		question_id,
		COALESCE(questionnaire_id, 0),
		COALESCE(question, ''),
		commodity_id,
		expense_id,
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM questions
	WHERE question_id = $1`

	return scanQuestionRow(r.db.QueryRow(query, id))
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewByIdQuestions method to query active Question by question_id
func (r *QuestionsRepository) ViewByIdQuestions(id string) (model.Question, error) {
	query := `SELECT
		question_id,
		COALESCE(questionnaire_id, 0),
		COALESCE(question, ''),
		commodity_id,
		expense_id,
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM questions
	WHERE question_id = $1
	AND COALESCE(is_deleted, 0) = 0`

	item, err := scanQuestionRow(r.db.QueryRow(query, id))
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR ViewByIdQuestions | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdQuestions | id: %q | found question: %+v\n", id, item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewAllQuestions method to query all active Questions
func (r *QuestionsRepository) ViewAllQuestions() ([]model.Question, error) {
	query := `SELECT
		question_id,
		COALESCE(questionnaire_id, 0),
		COALESCE(question, ''),
		commodity_id,
		expense_id,
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM questions
	WHERE COALESCE(is_deleted, 0) = 0`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllQuestions | query err: %w", err)
	}
	defer rows.Close()

	items := []model.Question{}
	for rows.Next() {
		item, err := scanQuestionRow(rows)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllQuestions | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllQuestions | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllQuestions | found %d question(s)\n", len(items))

	return items, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add CreateQuestions method to insert Question into questions table
func (r *QuestionsRepository) CreateQuestions(item model.Question) (model.Question, error) {
	if item.QuestionID == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(question_id), 0) + 1 FROM questions").Scan(&item.QuestionID)
		if err != nil {
			return model.Question{}, fmt.Errorf("ERROR CreateQuestions | next id err: %w", err)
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

	query := `INSERT INTO questions (
		question_id,
		questionnaire_id,
		question,
		commodity_id,
		expense_id,
		created_at,
		created_by,
		updated_at,
		updated_by,
		deleted_at,
		deleted_by,
		is_deleted
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

	_, err := r.db.Exec(
		query,
		item.QuestionID,
		item.QuestionnaireID,
		item.Question,
		item.CommodityID,
		item.ExpenseID,
		item.CreatedAt,
		item.CreatedBy,
		item.UpdatedAt,
		item.UpdatedBy,
		item.DeletedAt,
		item.DeletedBy,
		item.IsDeleted,
	)
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR CreateQuestions | question_id: %d | err: %w", item.QuestionID, err)
	}

	if err := insertAuditTrail(r.db, "questions", item.QuestionID, AuditActionCreate, "", nil, item, coalesceActor(item.CreatedBy, item.UpdatedBy)); err != nil {
		return model.Question{}, fmt.Errorf("ERROR CreateQuestions | question_id: %d | audit err: %w", item.QuestionID, err)
	}

	fmt.Printf("INFO CreateQuestions | created question: %+v\n", item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add UpdateByIdQuestions method to update Question by id in questions table
func (r *QuestionsRepository) UpdateByIdQuestions(id string, item model.Question) (model.Question, error) {
	oldItem, err := r.ViewByIdQuestions(id)
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR UpdateByIdQuestions | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE questions
	SET questionnaire_id = $1,
		question = $2,
		commodity_id = $3,
		expense_id = $4,
		updated_at = $5,
		updated_by = $6
	WHERE question_id = $7 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.QuestionnaireID,
		item.Question,
		item.CommodityID,
		item.ExpenseID,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR UpdateByIdQuestions | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR UpdateByIdQuestions | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Question{}, fmt.Errorf("ERROR UpdateByIdQuestions | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdQuestions(id)
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR UpdateByIdQuestions | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "questions", updatedItem.QuestionID, AuditActionUpdate, "", oldItem, updatedItem, coalesceActor(updatedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Question{}, fmt.Errorf("ERROR UpdateByIdQuestions | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdQuestions | id: %q | updated question: %+v\n", id, updatedItem)

	return updatedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add DeleteByIdQuestions method to soft-delete Question by id in questions table
func (r *QuestionsRepository) DeleteByIdQuestions(id string, item model.Question) (model.Question, error) {
	oldItem, err := r.ViewByIdQuestions(id)
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR DeleteByIdQuestions | id: %q | err: %w", id, err)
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

	query := `UPDATE questions
	SET updated_at = $1,
		updated_by = $2,
		deleted_at = $3,
		deleted_by = $4,
		is_deleted = 1
	WHERE question_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		updatedAt,
		updatedBy,
		deletedAt,
		deletedBy,
		id,
	)
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR DeleteByIdQuestions | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR DeleteByIdQuestions | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Question{}, fmt.Errorf("ERROR DeleteByIdQuestions | id: %q | err: %w", id, sql.ErrNoRows)
	}

	deletedItem, err := r.getByIdIncludeDeleted(id)
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR DeleteByIdQuestions | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "questions", deletedItem.QuestionID, AuditActionDelete, "", oldItem, deletedItem, coalesceActor(deletedItem.UpdatedBy, deletedItem.DeletedBy)); err != nil {
		return model.Question{}, fmt.Errorf("ERROR DeleteByIdQuestions | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdQuestions | id: %q | soft-deleted question: %+v\n", id, deletedItem)

	return deletedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add AmendByIdQuestions method to amend Question by id in questions table
func (r *QuestionsRepository) AmendByIdQuestions(id string, item model.Question) (model.Question, error) {
	oldItem, err := r.ViewByIdQuestions(id)
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR AmendByIdQuestions | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE questions
	SET questionnaire_id = $1,
		question = $2,
		commodity_id = $3,
		expense_id = $4,
		updated_at = $5,
		updated_by = $6
	WHERE question_id = $7 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.QuestionnaireID,
		item.Question,
		item.CommodityID,
		item.ExpenseID,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR AmendByIdQuestions | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR AmendByIdQuestions | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Question{}, fmt.Errorf("ERROR AmendByIdQuestions | id: %q | err: %w", id, sql.ErrNoRows)
	}

	amendedItem, err := r.ViewByIdQuestions(id)
	if err != nil {
		return model.Question{}, fmt.Errorf("ERROR AmendByIdQuestions | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "questions", amendedItem.QuestionID, AuditActionAmend, "", oldItem, amendedItem, coalesceActor(amendedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Question{}, fmt.Errorf("ERROR AmendByIdQuestions | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO AmendByIdQuestions | id: %q | amended question: %+v\n", id, amendedItem)

	return amendedItem, nil
}
