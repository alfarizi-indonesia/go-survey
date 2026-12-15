package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create RespondentsRepository for CRUD, soft-delete, and amend operations on respondents table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Update RespondentsRepository queries and scans to use education_id and income_id columns
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add audit_logs trailing record insertion for Create, Update, Delete, and Amend in RespondentsRepository
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey/internal/model"
)

type RespondentsRepository struct {
	db *sql.DB
}

func NewRespondentsRepository(db *sql.DB) *RespondentsRepository {
	return &RespondentsRepository{db: db}
}

func scanRespondentRow(scanner interface{ Scan(dest ...any) error }) (model.Respondent, error) {
	var item model.Respondent
	var educationID sql.NullInt64
	var incomeID sql.NullInt64
	var regionID sql.NullInt64

	err := scanner.Scan(
		&item.RespondentID,
		&item.Name,
		&item.DOB,
		&item.Address,
		&item.Phone,
		&item.Email,
		&item.Gender,
		&educationID,
		&incomeID,
		&regionID,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
		&item.IsDeleted,
	)
	if err != nil {
		return model.Respondent{}, err
	}
	if educationID.Valid {
		v := int(educationID.Int64)
		item.EducationID = &v
	}
	if incomeID.Valid {
		v := int(incomeID.Int64)
		item.IncomeID = &v
	}
	if regionID.Valid {
		v := int(regionID.Int64)
		item.RegionID = &v
	}

	return item, nil
}

func (r *RespondentsRepository) getByIdIncludeDeleted(id string) (model.Respondent, error) {
	query := `SELECT
		respondent_id,
		COALESCE(name, ''),
		COALESCE(dob, ''),
		COALESCE(address, ''),
		COALESCE(phone, ''),
		COALESCE(email, ''),
		COALESCE(gender, ''),
		education_id,
		income_id,
		region_id,
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM respondents
	WHERE respondent_id = $1`

	return scanRespondentRow(r.db.QueryRow(query, id))
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewByIdRespondents method to query active Respondent by respondent_id
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Select education_id and income_id columns in ViewByIdRespondents
func (r *RespondentsRepository) ViewByIdRespondents(id string) (model.Respondent, error) {
	query := `SELECT
		respondent_id,
		COALESCE(name, ''),
		COALESCE(dob, ''),
		COALESCE(address, ''),
		COALESCE(phone, ''),
		COALESCE(email, ''),
		COALESCE(gender, ''),
		education_id,
		income_id,
		region_id,
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM respondents
	WHERE respondent_id = $1
	AND COALESCE(is_deleted, 0) = 0`

	item, err := scanRespondentRow(r.db.QueryRow(query, id))
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR ViewByIdRespondents | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdRespondents | id: %q | found respondent: %+v\n", id, item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewAllRespondents method to query all active Respondents
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Select education_id and income_id columns in ViewAllRespondents
func (r *RespondentsRepository) ViewAllRespondents() ([]model.Respondent, error) {
	query := `SELECT
		respondent_id,
		COALESCE(name, ''),
		COALESCE(dob, ''),
		COALESCE(address, ''),
		COALESCE(phone, ''),
		COALESCE(email, ''),
		COALESCE(gender, ''),
		education_id,
		income_id,
		region_id,
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM respondents
	WHERE COALESCE(is_deleted, 0) = 0`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllRespondents | query err: %w", err)
	}
	defer rows.Close()

	items := []model.Respondent{}
	for rows.Next() {
		item, err := scanRespondentRow(rows)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllRespondents | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllRespondents | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllRespondents | found %d respondent(s)\n", len(items))

	return items, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add CreateRespondents method to insert Respondent into respondents table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Insert education_id and income_id columns in CreateRespondents
func (r *RespondentsRepository) CreateRespondents(item model.Respondent) (model.Respondent, error) {
	if item.RespondentID == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(respondent_id), 0) + 1 FROM respondents").Scan(&item.RespondentID)
		if err != nil {
			return model.Respondent{}, fmt.Errorf("ERROR CreateRespondents | next id err: %w", err)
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

	query := `INSERT INTO respondents (
		respondent_id,
		name,
		dob,
		address,
		phone,
		email,
		gender,
		education_id,
		income_id,
		region_id,
		created_at,
		created_by,
		updated_at,
		updated_by,
		deleted_at,
		deleted_by,
		is_deleted
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)`

	_, err := r.db.Exec(
		query,
		item.RespondentID,
		item.Name,
		item.DOB,
		item.Address,
		item.Phone,
		item.Email,
		item.Gender,
		item.EducationID,
		item.IncomeID,
		item.RegionID,
		item.CreatedAt,
		item.CreatedBy,
		item.UpdatedAt,
		item.UpdatedBy,
		item.DeletedAt,
		item.DeletedBy,
		item.IsDeleted,
	)
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR CreateRespondents | respondent_id: %d | err: %w", item.RespondentID, err)
	}

	if err := insertAuditTrail(r.db, "respondents", item.RespondentID, AuditActionCreate, "", nil, item, coalesceActor(item.CreatedBy, item.UpdatedBy)); err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR CreateRespondents | respondent_id: %d | audit err: %w", item.RespondentID, err)
	}

	fmt.Printf("INFO CreateRespondents | created respondent: %+v\n", item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add UpdateByIdRespondents method to update Respondent by id in respondents table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Update education_id and income_id columns in UpdateByIdRespondents
func (r *RespondentsRepository) UpdateByIdRespondents(id string, item model.Respondent) (model.Respondent, error) {
	oldItem, err := r.ViewByIdRespondents(id)
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR UpdateByIdRespondents | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE respondents
	SET name = $1,
		dob = $2,
		address = $3,
		phone = $4,
		email = $5,
		gender = $6,
		education_id = $7,
		income_id = $8,
		region_id = $9,
		updated_at = $10,
		updated_by = $11
	WHERE respondent_id = $12 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.DOB,
		item.Address,
		item.Phone,
		item.Email,
		item.Gender,
		item.EducationID,
		item.IncomeID,
		item.RegionID,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR UpdateByIdRespondents | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR UpdateByIdRespondents | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Respondent{}, fmt.Errorf("ERROR UpdateByIdRespondents | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdRespondents(id)
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR UpdateByIdRespondents | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "respondents", updatedItem.RespondentID, AuditActionUpdate, "", oldItem, updatedItem, coalesceActor(updatedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR UpdateByIdRespondents | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdRespondents | id: %q | updated respondent: %+v\n", id, updatedItem)

	return updatedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add DeleteByIdRespondents method to soft-delete Respondent by id in respondents table
func (r *RespondentsRepository) DeleteByIdRespondents(id string, item model.Respondent) (model.Respondent, error) {
	oldItem, err := r.ViewByIdRespondents(id)
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR DeleteByIdRespondents | id: %q | err: %w", id, err)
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

	query := `UPDATE respondents
	SET updated_at = $1,
		updated_by = $2,
		deleted_at = $3,
		deleted_by = $4,
		is_deleted = 1
	WHERE respondent_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		updatedAt,
		updatedBy,
		deletedAt,
		deletedBy,
		id,
	)
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR DeleteByIdRespondents | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR DeleteByIdRespondents | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Respondent{}, fmt.Errorf("ERROR DeleteByIdRespondents | id: %q | err: %w", id, sql.ErrNoRows)
	}

	deletedItem, err := r.getByIdIncludeDeleted(id)
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR DeleteByIdRespondents | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "respondents", deletedItem.RespondentID, AuditActionDelete, "", oldItem, deletedItem, coalesceActor(deletedItem.UpdatedBy, deletedItem.DeletedBy)); err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR DeleteByIdRespondents | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdRespondents | id: %q | soft-deleted respondent: %+v\n", id, deletedItem)

	return deletedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add AmendByIdRespondents method to amend Respondent by id in respondents table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Update education_id and income_id columns in AmendByIdRespondents
func (r *RespondentsRepository) AmendByIdRespondents(id string, item model.Respondent) (model.Respondent, error) {
	oldItem, err := r.ViewByIdRespondents(id)
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR AmendByIdRespondents | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE respondents
	SET name = $1,
		dob = $2,
		address = $3,
		phone = $4,
		email = $5,
		gender = $6,
		education_id = $7,
		income_id = $8,
		region_id = $9,
		updated_at = $10,
		updated_by = $11
	WHERE respondent_id = $12 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.DOB,
		item.Address,
		item.Phone,
		item.Email,
		item.Gender,
		item.EducationID,
		item.IncomeID,
		item.RegionID,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR AmendByIdRespondents | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR AmendByIdRespondents | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Respondent{}, fmt.Errorf("ERROR AmendByIdRespondents | id: %q | err: %w", id, sql.ErrNoRows)
	}

	amendedItem, err := r.ViewByIdRespondents(id)
	if err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR AmendByIdRespondents | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "respondents", amendedItem.RespondentID, AuditActionAmend, "", oldItem, amendedItem, coalesceActor(amendedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Respondent{}, fmt.Errorf("ERROR AmendByIdRespondents | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO AmendByIdRespondents | id: %q | amended respondent: %+v\n", id, amendedItem)

	return amendedItem, nil
}
