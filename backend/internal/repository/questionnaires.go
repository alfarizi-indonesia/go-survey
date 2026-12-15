package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create QuestionnairesRepository for CRUD, soft-delete, and amend operations on questionnaires table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add audit_logs trailing record insertion for Create, Update, Delete, and Amend in QuestionnairesRepository
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey/internal/model"
)

type QuestionnairesRepository struct {
	db *sql.DB
}

func NewQuestionnairesRepository(db *sql.DB) *QuestionnairesRepository {
	return &QuestionnairesRepository{db: db}
}

func (r *QuestionnairesRepository) getByIdIncludeDeleted(id string) (model.Questionnaire, error) {
	var item model.Questionnaire

	query := `SELECT
		questionnaire_id,
		COALESCE(subject, ''),
		COALESCE(description, ''),
		COALESCE(is_commodity, 0),
		COALESCE(is_expense, 0),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM questionnaires
	WHERE questionnaire_id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&item.QuestionnaireID,
		&item.Subject,
		&item.Description,
		&item.IsCommodity,
		&item.IsExpense,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
		&item.IsDeleted,
	)
	if err != nil {
		return model.Questionnaire{}, err
	}

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewByIdQuestionnaires method to query active Questionnaire by questionnaire_id
func (r *QuestionnairesRepository) ViewByIdQuestionnaires(id string) (model.Questionnaire, error) {
	var item model.Questionnaire

	query := `SELECT
		questionnaire_id,
		COALESCE(subject, ''),
		COALESCE(description, ''),
		COALESCE(is_commodity, 0),
		COALESCE(is_expense, 0),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM questionnaires
	WHERE questionnaire_id = $1
	AND COALESCE(is_deleted, 0) = 0`

	err := r.db.QueryRow(query, id).Scan(
		&item.QuestionnaireID,
		&item.Subject,
		&item.Description,
		&item.IsCommodity,
		&item.IsExpense,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
		&item.IsDeleted,
	)
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR ViewByIdQuestionnaires | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdQuestionnaires | id: %q | found questionnaire: %+v\n", id, item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewAllQuestionnaires method to query all active Questionnaires
func (r *QuestionnairesRepository) ViewAllQuestionnaires() ([]model.Questionnaire, error) {
	query := `SELECT
		questionnaire_id,
		COALESCE(subject, ''),
		COALESCE(description, ''),
		COALESCE(is_commodity, 0),
		COALESCE(is_expense, 0),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM questionnaires
	WHERE COALESCE(is_deleted, 0) = 0`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllQuestionnaires | query err: %w", err)
	}
	defer rows.Close()

	items := []model.Questionnaire{}
	for rows.Next() {
		var item model.Questionnaire
		err := rows.Scan(
			&item.QuestionnaireID,
			&item.Subject,
			&item.Description,
			&item.IsCommodity,
			&item.IsExpense,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
			&item.DeletedAt,
			&item.DeletedBy,
			&item.IsDeleted,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllQuestionnaires | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllQuestionnaires | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllQuestionnaires | found %d questionnaire(s)\n", len(items))

	return items, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add CreateQuestionnaires method to insert Questionnaire into questionnaires table
func (r *QuestionnairesRepository) CreateQuestionnaires(item model.Questionnaire) (model.Questionnaire, error) {
	if item.QuestionnaireID == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(questionnaire_id), 0) + 1 FROM questionnaires").Scan(&item.QuestionnaireID)
		if err != nil {
			return model.Questionnaire{}, fmt.Errorf("ERROR CreateQuestionnaires | next id err: %w", err)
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

	query := `INSERT INTO questionnaires (
		questionnaire_id,
		subject,
		description,
		is_commodity,
		is_expense,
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
		item.QuestionnaireID,
		item.Subject,
		item.Description,
		item.IsCommodity,
		item.IsExpense,
		item.CreatedAt,
		item.CreatedBy,
		item.UpdatedAt,
		item.UpdatedBy,
		item.DeletedAt,
		item.DeletedBy,
		item.IsDeleted,
	)
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR CreateQuestionnaires | questionnaire_id: %d | err: %w", item.QuestionnaireID, err)
	}

	if err := insertAuditTrail(r.db, "questionnaires", item.QuestionnaireID, AuditActionCreate, "", nil, item, coalesceActor(item.CreatedBy, item.UpdatedBy)); err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR CreateQuestionnaires | questionnaire_id: %d | audit err: %w", item.QuestionnaireID, err)
	}

	fmt.Printf("INFO CreateQuestionnaires | created questionnaire: %+v\n", item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add UpdateByIdQuestionnaires method to update Questionnaire by id in questionnaires table
func (r *QuestionnairesRepository) UpdateByIdQuestionnaires(id string, item model.Questionnaire) (model.Questionnaire, error) {
	oldItem, err := r.ViewByIdQuestionnaires(id)
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR UpdateByIdQuestionnaires | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE questionnaires
	SET subject = $1,
		description = $2,
		is_commodity = $3,
		is_expense = $4,
		updated_at = $5,
		updated_by = $6
	WHERE questionnaire_id = $7 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Subject,
		item.Description,
		item.IsCommodity,
		item.IsExpense,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR UpdateByIdQuestionnaires | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR UpdateByIdQuestionnaires | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Questionnaire{}, fmt.Errorf("ERROR UpdateByIdQuestionnaires | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdQuestionnaires(id)
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR UpdateByIdQuestionnaires | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "questionnaires", updatedItem.QuestionnaireID, AuditActionUpdate, "", oldItem, updatedItem, coalesceActor(updatedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR UpdateByIdQuestionnaires | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdQuestionnaires | id: %q | updated questionnaire: %+v\n", id, updatedItem)

	return updatedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add DeleteByIdQuestionnaires method to soft-delete Questionnaire by id in questionnaires table
func (r *QuestionnairesRepository) DeleteByIdQuestionnaires(id string, item model.Questionnaire) (model.Questionnaire, error) {
	oldItem, err := r.ViewByIdQuestionnaires(id)
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR DeleteByIdQuestionnaires | id: %q | err: %w", id, err)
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

	query := `UPDATE questionnaires
	SET updated_at = $1,
		updated_by = $2,
		deleted_at = $3,
		deleted_by = $4,
		is_deleted = 1
	WHERE questionnaire_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		updatedAt,
		updatedBy,
		deletedAt,
		deletedBy,
		id,
	)
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR DeleteByIdQuestionnaires | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR DeleteByIdQuestionnaires | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Questionnaire{}, fmt.Errorf("ERROR DeleteByIdQuestionnaires | id: %q | err: %w", id, sql.ErrNoRows)
	}

	deletedItem, err := r.getByIdIncludeDeleted(id)
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR DeleteByIdQuestionnaires | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "questionnaires", deletedItem.QuestionnaireID, AuditActionDelete, "", oldItem, deletedItem, coalesceActor(deletedItem.UpdatedBy, deletedItem.DeletedBy)); err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR DeleteByIdQuestionnaires | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdQuestionnaires | id: %q | soft-deleted questionnaire: %+v\n", id, deletedItem)

	return deletedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add AmendByIdQuestionnaires method to amend Questionnaire by id in questionnaires table
func (r *QuestionnairesRepository) AmendByIdQuestionnaires(id string, item model.Questionnaire) (model.Questionnaire, error) {
	oldItem, err := r.ViewByIdQuestionnaires(id)
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR AmendByIdQuestionnaires | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE questionnaires
	SET subject = $1,
		description = $2,
		is_commodity = $3,
		is_expense = $4,
		updated_at = $5,
		updated_by = $6
	WHERE questionnaire_id = $7 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Subject,
		item.Description,
		item.IsCommodity,
		item.IsExpense,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR AmendByIdQuestionnaires | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR AmendByIdQuestionnaires | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Questionnaire{}, fmt.Errorf("ERROR AmendByIdQuestionnaires | id: %q | err: %w", id, sql.ErrNoRows)
	}

	amendedItem, err := r.ViewByIdQuestionnaires(id)
	if err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR AmendByIdQuestionnaires | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "questionnaires", amendedItem.QuestionnaireID, AuditActionAmend, "", oldItem, amendedItem, coalesceActor(amendedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Questionnaire{}, fmt.Errorf("ERROR AmendByIdQuestionnaires | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO AmendByIdQuestionnaires | id: %q | amended questionnaire: %+v\n", id, amendedItem)

	return amendedItem, nil
}
