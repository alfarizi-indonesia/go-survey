package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create ExpensesRepository for CRUD, soft-delete, and amend operations on expenses table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add audit_logs trailing record insertion for Create, Update, Delete, and Amend in ExpensesRepository
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey/internal/model"
)

type ExpensesRepository struct {
	db *sql.DB
}

func NewExpensesRepository(db *sql.DB) *ExpensesRepository {
	return &ExpensesRepository{db: db}
}

func (r *ExpensesRepository) getByIdIncludeDeleted(id string) (model.Expense, error) {
	var item model.Expense

	query := `SELECT
		expense_id,
		COALESCE(name, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(CAST(is_deleted AS INTEGER), 0)
	FROM expenses
	WHERE expense_id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&item.ExpenseID,
		&item.Name,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
		&item.IsDeleted,
	)
	if err != nil {
		return model.Expense{}, err
	}

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewByIdExpenses method to query active Expense by expense_id
func (r *ExpensesRepository) ViewByIdExpenses(id string) (model.Expense, error) {
	var item model.Expense

	query := `SELECT
		expense_id,
		COALESCE(name, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(CAST(is_deleted AS INTEGER), 0)
	FROM expenses
	WHERE expense_id = $1
	AND COALESCE(CAST(is_deleted AS INTEGER), 0) = 0`

	err := r.db.QueryRow(query, id).Scan(
		&item.ExpenseID,
		&item.Name,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
		&item.IsDeleted,
	)
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR ViewByIdExpenses | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdExpenses | id: %q | found expense: %+v\n", id, item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewAllExpenses method to query all active Expenses
func (r *ExpensesRepository) ViewAllExpenses() ([]model.Expense, error) {
	query := `SELECT
		expense_id,
		COALESCE(name, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(CAST(is_deleted AS INTEGER), 0)
	FROM expenses
	WHERE COALESCE(CAST(is_deleted AS INTEGER), 0) = 0`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllExpenses | query err: %w", err)
	}
	defer rows.Close()

	items := []model.Expense{}
	for rows.Next() {
		var item model.Expense
		err := rows.Scan(
			&item.ExpenseID,
			&item.Name,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
			&item.DeletedAt,
			&item.DeletedBy,
			&item.IsDeleted,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllExpenses | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllExpenses | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllExpenses | found %d expense(s)\n", len(items))

	return items, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add CreateExpenses method to insert Expense into expenses table
func (r *ExpensesRepository) CreateExpenses(item model.Expense) (model.Expense, error) {
	if item.ExpenseID == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(expense_id), 0) + 1 FROM expenses").Scan(&item.ExpenseID)
		if err != nil {
			return model.Expense{}, fmt.Errorf("ERROR CreateExpenses | next id err: %w", err)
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

	query := `INSERT INTO expenses (
		expense_id,
		name,
		created_at,
		created_by,
		updated_at,
		updated_by,
		deleted_at,
		deleted_by,
		is_deleted
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := r.db.Exec(
		query,
		item.ExpenseID,
		item.Name,
		item.CreatedAt,
		item.CreatedBy,
		item.UpdatedAt,
		item.UpdatedBy,
		item.DeletedAt,
		item.DeletedBy,
		item.IsDeleted,
	)
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR CreateExpenses | expense_id: %d | err: %w", item.ExpenseID, err)
	}

	if err := insertAuditTrail(r.db, "expenses", item.ExpenseID, AuditActionCreate, "", nil, item, coalesceActor(item.CreatedBy, item.UpdatedBy)); err != nil {
		return model.Expense{}, fmt.Errorf("ERROR CreateExpenses | expense_id: %d | audit err: %w", item.ExpenseID, err)
	}

	fmt.Printf("INFO CreateExpenses | created expense: %+v\n", item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add UpdateByIdExpenses method to update Expense by id in expenses table
func (r *ExpensesRepository) UpdateByIdExpenses(id string, item model.Expense) (model.Expense, error) {
	oldItem, err := r.ViewByIdExpenses(id)
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR UpdateByIdExpenses | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE expenses
	SET name = $1,
		updated_at = $2,
		updated_by = $3
	WHERE expense_id = $4 AND COALESCE(CAST(is_deleted AS INTEGER), 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR UpdateByIdExpenses | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR UpdateByIdExpenses | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Expense{}, fmt.Errorf("ERROR UpdateByIdExpenses | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdExpenses(id)
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR UpdateByIdExpenses | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "expenses", updatedItem.ExpenseID, AuditActionUpdate, "", oldItem, updatedItem, coalesceActor(updatedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Expense{}, fmt.Errorf("ERROR UpdateByIdExpenses | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdExpenses | id: %q | updated expense: %+v\n", id, updatedItem)

	return updatedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add DeleteByIdExpenses method to soft-delete Expense by id in expenses table
func (r *ExpensesRepository) DeleteByIdExpenses(id string, item model.Expense) (model.Expense, error) {
	oldItem, err := r.ViewByIdExpenses(id)
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR DeleteByIdExpenses | id: %q | err: %w", id, err)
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

	query := `UPDATE expenses
	SET updated_at = $1,
		updated_by = $2,
		deleted_at = $3,
		deleted_by = $4,
		is_deleted = 1
	WHERE expense_id = $5 AND COALESCE(CAST(is_deleted AS INTEGER), 0) = 0`

	result, err := r.db.Exec(
		query,
		updatedAt,
		updatedBy,
		deletedAt,
		deletedBy,
		id,
	)
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR DeleteByIdExpenses | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR DeleteByIdExpenses | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Expense{}, fmt.Errorf("ERROR DeleteByIdExpenses | id: %q | err: %w", id, sql.ErrNoRows)
	}

	deletedItem, err := r.getByIdIncludeDeleted(id)
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR DeleteByIdExpenses | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "expenses", deletedItem.ExpenseID, AuditActionDelete, "", oldItem, deletedItem, coalesceActor(deletedItem.UpdatedBy, deletedItem.DeletedBy)); err != nil {
		return model.Expense{}, fmt.Errorf("ERROR DeleteByIdExpenses | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdExpenses | id: %q | soft-deleted expense: %+v\n", id, deletedItem)

	return deletedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add AmendByIdExpenses method to amend Expense by id in expenses table
func (r *ExpensesRepository) AmendByIdExpenses(id string, item model.Expense) (model.Expense, error) {
	oldItem, err := r.ViewByIdExpenses(id)
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR AmendByIdExpenses | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE expenses
	SET name = $1,
		updated_at = $2,
		updated_by = $3
	WHERE expense_id = $4 AND COALESCE(CAST(is_deleted AS INTEGER), 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR AmendByIdExpenses | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR AmendByIdExpenses | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Expense{}, fmt.Errorf("ERROR AmendByIdExpenses | id: %q | err: %w", id, sql.ErrNoRows)
	}

	amendedItem, err := r.ViewByIdExpenses(id)
	if err != nil {
		return model.Expense{}, fmt.Errorf("ERROR AmendByIdExpenses | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "expenses", amendedItem.ExpenseID, AuditActionAmend, "", oldItem, amendedItem, coalesceActor(amendedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Expense{}, fmt.Errorf("ERROR AmendByIdExpenses | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO AmendByIdExpenses | id: %q | amended expense: %+v\n", id, amendedItem)

	return amendedItem, nil
}
