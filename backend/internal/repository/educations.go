package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create EducationsRepository for CRUD, soft-delete, and amend operations on ref_educations table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add audit_logs trailing record insertion for Create, Update, Delete, and Amend in EducationsRepository
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey/internal/model"
)

type EducationsRepository struct {
	db *sql.DB
}

func NewEducationsRepository(db *sql.DB) *EducationsRepository {
	return &EducationsRepository{db: db}
}

func (r *EducationsRepository) getByIdIncludeDeleted(id string) (model.Education, error) {
	var item model.Education

	query := `SELECT
		education_id,
		COALESCE(name, ''),
		COALESCE(description, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM ref_educations
	WHERE education_id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&item.EducationID,
		&item.Name,
		&item.Description,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
		&item.IsDeleted,
	)
	if err != nil {
		return model.Education{}, err
	}

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add ViewByIdEducations method to query active Education by education_id
func (r *EducationsRepository) ViewByIdEducations(id string) (model.Education, error) {
	var item model.Education

	query := `SELECT
		education_id,
		COALESCE(name, ''),
		COALESCE(description, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM ref_educations
	WHERE education_id = $1
	AND COALESCE(is_deleted, 0) = 0`

	err := r.db.QueryRow(query, id).Scan(
		&item.EducationID,
		&item.Name,
		&item.Description,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
		&item.IsDeleted,
	)
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR ViewByIdEducations | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdEducations | id: %q | found education: %+v\n", id, item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add ViewAllEducations method to query all active Educations
func (r *EducationsRepository) ViewAllEducations() ([]model.Education, error) {
	query := `SELECT
		education_id,
		COALESCE(name, ''),
		COALESCE(description, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM ref_educations
	WHERE COALESCE(is_deleted, 0) = 0`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllEducations | query err: %w", err)
	}
	defer rows.Close()

	items := []model.Education{}
	for rows.Next() {
		var item model.Education
		err := rows.Scan(
			&item.EducationID,
			&item.Name,
			&item.Description,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
			&item.DeletedAt,
			&item.DeletedBy,
			&item.IsDeleted,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllEducations | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllEducations | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllEducations | found %d education(s)\n", len(items))

	return items, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add CreateEducations method to insert Education into ref_educations table
func (r *EducationsRepository) CreateEducations(item model.Education) (model.Education, error) {
	if item.EducationID == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(education_id), 0) + 1 FROM ref_educations").Scan(&item.EducationID)
		if err != nil {
			return model.Education{}, fmt.Errorf("ERROR CreateEducations | next id err: %w", err)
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

	query := `INSERT INTO ref_educations (
		education_id,
		name,
		description,
		created_at,
		created_by,
		updated_at,
		updated_by,
		deleted_at,
		deleted_by,
		is_deleted
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := r.db.Exec(
		query,
		item.EducationID,
		item.Name,
		item.Description,
		item.CreatedAt,
		item.CreatedBy,
		item.UpdatedAt,
		item.UpdatedBy,
		item.DeletedAt,
		item.DeletedBy,
		item.IsDeleted,
	)
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR CreateEducations | education_id: %d | err: %w", item.EducationID, err)
	}

	if err := insertAuditTrail(r.db, "ref_educations", item.EducationID, AuditActionCreate, "", nil, item, coalesceActor(item.CreatedBy, item.UpdatedBy)); err != nil {
		return model.Education{}, fmt.Errorf("ERROR CreateEducations | education_id: %d | audit err: %w", item.EducationID, err)
	}

	fmt.Printf("INFO CreateEducations | created education: %+v\n", item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add UpdateByIdEducations method to update Education by id in ref_educations table
func (r *EducationsRepository) UpdateByIdEducations(id string, item model.Education) (model.Education, error) {
	oldItem, err := r.ViewByIdEducations(id)
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR UpdateByIdEducations | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE ref_educations
	SET name = $1,
		description = $2,
		updated_at = $3,
		updated_by = $4
	WHERE education_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.Description,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR UpdateByIdEducations | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR UpdateByIdEducations | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Education{}, fmt.Errorf("ERROR UpdateByIdEducations | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdEducations(id)
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR UpdateByIdEducations | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "ref_educations", updatedItem.EducationID, AuditActionUpdate, "", oldItem, updatedItem, coalesceActor(updatedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Education{}, fmt.Errorf("ERROR UpdateByIdEducations | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdEducations | id: %q | updated education: %+v\n", id, updatedItem)

	return updatedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add DeleteByIdEducations method to soft-delete Education by id in ref_educations table
func (r *EducationsRepository) DeleteByIdEducations(id string, item model.Education) (model.Education, error) {
	oldItem, err := r.ViewByIdEducations(id)
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR DeleteByIdEducations | id: %q | err: %w", id, err)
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

	query := `UPDATE ref_educations
	SET updated_at = $1,
		updated_by = $2,
		deleted_at = $3,
		deleted_by = $4,
		is_deleted = 1
	WHERE education_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		updatedAt,
		updatedBy,
		deletedAt,
		deletedBy,
		id,
	)
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR DeleteByIdEducations | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR DeleteByIdEducations | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Education{}, fmt.Errorf("ERROR DeleteByIdEducations | id: %q | err: %w", id, sql.ErrNoRows)
	}

	deletedItem, err := r.getByIdIncludeDeleted(id)
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR DeleteByIdEducations | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "ref_educations", deletedItem.EducationID, AuditActionDelete, "", oldItem, deletedItem, coalesceActor(deletedItem.UpdatedBy, deletedItem.DeletedBy)); err != nil {
		return model.Education{}, fmt.Errorf("ERROR DeleteByIdEducations | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdEducations | id: %q | soft-deleted education: %+v\n", id, deletedItem)

	return deletedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add AmendByIdEducations method to amend Education by id in ref_educations table
func (r *EducationsRepository) AmendByIdEducations(id string, item model.Education) (model.Education, error) {
	oldItem, err := r.ViewByIdEducations(id)
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR AmendByIdEducations | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE ref_educations
	SET name = $1,
		description = $2,
		updated_at = $3,
		updated_by = $4
	WHERE education_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.Description,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR AmendByIdEducations | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR AmendByIdEducations | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Education{}, fmt.Errorf("ERROR AmendByIdEducations | id: %q | err: %w", id, sql.ErrNoRows)
	}

	amendedItem, err := r.ViewByIdEducations(id)
	if err != nil {
		return model.Education{}, fmt.Errorf("ERROR AmendByIdEducations | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "ref_educations", amendedItem.EducationID, AuditActionAmend, "", oldItem, amendedItem, coalesceActor(amendedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Education{}, fmt.Errorf("ERROR AmendByIdEducations | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO AmendByIdEducations | id: %q | amended education: %+v\n", id, amendedItem)

	return amendedItem, nil
}
