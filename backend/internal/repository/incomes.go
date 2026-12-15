package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create IncomesRepository for CRUD, soft-delete, and amend operations on ref_incomes table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add audit_logs trailing record insertion for Create, Update, Delete, and Amend in IncomesRepository
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey/internal/model"
)

type IncomesRepository struct {
	db *sql.DB
}

func NewIncomesRepository(db *sql.DB) *IncomesRepository {
	return &IncomesRepository{db: db}
}

func (r *IncomesRepository) getByIdIncludeDeleted(id string) (model.Income, error) {
	var item model.Income

	query := `SELECT
		income_id,
		COALESCE(name, ''),
		COALESCE(description, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM ref_incomes
	WHERE income_id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&item.IncomeID,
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
		return model.Income{}, err
	}

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add ViewByIdIncomes method to query active Income by income_id
func (r *IncomesRepository) ViewByIdIncomes(id string) (model.Income, error) {
	var item model.Income

	query := `SELECT
		income_id,
		COALESCE(name, ''),
		COALESCE(description, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM ref_incomes
	WHERE income_id = $1
	AND COALESCE(is_deleted, 0) = 0`

	err := r.db.QueryRow(query, id).Scan(
		&item.IncomeID,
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
		return model.Income{}, fmt.Errorf("ERROR ViewByIdIncomes | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdIncomes | id: %q | found income: %+v\n", id, item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add ViewAllIncomes method to query all active Incomes
func (r *IncomesRepository) ViewAllIncomes() ([]model.Income, error) {
	query := `SELECT
		income_id,
		COALESCE(name, ''),
		COALESCE(description, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM ref_incomes
	WHERE COALESCE(is_deleted, 0) = 0`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllIncomes | query err: %w", err)
	}
	defer rows.Close()

	items := []model.Income{}
	for rows.Next() {
		var item model.Income
		err := rows.Scan(
			&item.IncomeID,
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
			return nil, fmt.Errorf("ERROR ViewAllIncomes | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllIncomes | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllIncomes | found %d income(s)\n", len(items))

	return items, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add CreateIncomes method to insert Income into ref_incomes table
func (r *IncomesRepository) CreateIncomes(item model.Income) (model.Income, error) {
	if item.IncomeID == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(income_id), 0) + 1 FROM ref_incomes").Scan(&item.IncomeID)
		if err != nil {
			return model.Income{}, fmt.Errorf("ERROR CreateIncomes | next id err: %w", err)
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

	query := `INSERT INTO ref_incomes (
		income_id,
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
		item.IncomeID,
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
		return model.Income{}, fmt.Errorf("ERROR CreateIncomes | income_id: %d | err: %w", item.IncomeID, err)
	}

	if err := insertAuditTrail(r.db, "ref_incomes", item.IncomeID, AuditActionCreate, "", nil, item, coalesceActor(item.CreatedBy, item.UpdatedBy)); err != nil {
		return model.Income{}, fmt.Errorf("ERROR CreateIncomes | income_id: %d | audit err: %w", item.IncomeID, err)
	}

	fmt.Printf("INFO CreateIncomes | created income: %+v\n", item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add UpdateByIdIncomes method to update Income by id in ref_incomes table
func (r *IncomesRepository) UpdateByIdIncomes(id string, item model.Income) (model.Income, error) {
	oldItem, err := r.ViewByIdIncomes(id)
	if err != nil {
		return model.Income{}, fmt.Errorf("ERROR UpdateByIdIncomes | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE ref_incomes
	SET name = $1,
		description = $2,
		updated_at = $3,
		updated_by = $4
	WHERE income_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.Description,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Income{}, fmt.Errorf("ERROR UpdateByIdIncomes | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Income{}, fmt.Errorf("ERROR UpdateByIdIncomes | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Income{}, fmt.Errorf("ERROR UpdateByIdIncomes | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdIncomes(id)
	if err != nil {
		return model.Income{}, fmt.Errorf("ERROR UpdateByIdIncomes | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "ref_incomes", updatedItem.IncomeID, AuditActionUpdate, "", oldItem, updatedItem, coalesceActor(updatedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Income{}, fmt.Errorf("ERROR UpdateByIdIncomes | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdIncomes | id: %q | updated income: %+v\n", id, updatedItem)

	return updatedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add DeleteByIdIncomes method to soft-delete Income by id in ref_incomes table
func (r *IncomesRepository) DeleteByIdIncomes(id string, item model.Income) (model.Income, error) {
	oldItem, err := r.ViewByIdIncomes(id)
	if err != nil {
		return model.Income{}, fmt.Errorf("ERROR DeleteByIdIncomes | id: %q | err: %w", id, err)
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

	query := `UPDATE ref_incomes
	SET updated_at = $1,
		updated_by = $2,
		deleted_at = $3,
		deleted_by = $4,
		is_deleted = 1
	WHERE income_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		updatedAt,
		updatedBy,
		deletedAt,
		deletedBy,
		id,
	)
	if err != nil {
		return model.Income{}, fmt.Errorf("ERROR DeleteByIdIncomes | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Income{}, fmt.Errorf("ERROR DeleteByIdIncomes | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Income{}, fmt.Errorf("ERROR DeleteByIdIncomes | id: %q | err: %w", id, sql.ErrNoRows)
	}

	deletedItem, err := r.getByIdIncludeDeleted(id)
	if err != nil {
		return model.Income{}, fmt.Errorf("ERROR DeleteByIdIncomes | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "ref_incomes", deletedItem.IncomeID, AuditActionDelete, "", oldItem, deletedItem, coalesceActor(deletedItem.UpdatedBy, deletedItem.DeletedBy)); err != nil {
		return model.Income{}, fmt.Errorf("ERROR DeleteByIdIncomes | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdIncomes | id: %q | soft-deleted income: %+v\n", id, deletedItem)

	return deletedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add AmendByIdIncomes method to amend Income by id in ref_incomes table
func (r *IncomesRepository) AmendByIdIncomes(id string, item model.Income) (model.Income, error) {
	oldItem, err := r.ViewByIdIncomes(id)
	if err != nil {
		return model.Income{}, fmt.Errorf("ERROR AmendByIdIncomes | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE ref_incomes
	SET name = $1,
		description = $2,
		updated_at = $3,
		updated_by = $4
	WHERE income_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.Description,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Income{}, fmt.Errorf("ERROR AmendByIdIncomes | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Income{}, fmt.Errorf("ERROR AmendByIdIncomes | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Income{}, fmt.Errorf("ERROR AmendByIdIncomes | id: %q | err: %w", id, sql.ErrNoRows)
	}

	amendedItem, err := r.ViewByIdIncomes(id)
	if err != nil {
		return model.Income{}, fmt.Errorf("ERROR AmendByIdIncomes | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "ref_incomes", amendedItem.IncomeID, AuditActionAmend, "", oldItem, amendedItem, coalesceActor(amendedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Income{}, fmt.Errorf("ERROR AmendByIdIncomes | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO AmendByIdIncomes | id: %q | amended income: %+v\n", id, amendedItem)

	return amendedItem, nil
}
