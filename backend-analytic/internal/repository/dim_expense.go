package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimExpenseRepository for CRUD, SCD2 expire, and amend operations on dim_expense table
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey-analytic/internal/model"
)

type DimExpenseRepository struct {
	db *sql.DB
}

func NewDimExpenseRepository(db *sql.DB) *DimExpenseRepository {
	return &DimExpenseRepository{db: db}
}

func (r *DimExpenseRepository) getByIdIncludeExpired(id string) (model.DimExpense, error) {
	var item model.DimExpense

	query := `SELECT
		expense_sk,
		expense_id,
		COALESCE(expense_name, ''),
		COALESCE(effective_from, ''),
		COALESCE(effective_to, ''),
		COALESCE(is_current, 0)
	FROM dim_expense
	WHERE expense_sk = $1`

	err := r.db.QueryRow(query, id).Scan(
		&item.ExpenseSK,
		&item.ExpenseID,
		&item.ExpenseName,
		&item.EffectiveFrom,
		&item.EffectiveTo,
		&item.IsCurrent,
	)
	if err != nil {
		return model.DimExpense{}, err
	}

	return item, nil
}

func (r *DimExpenseRepository) ViewByIdDimExpense(id string) (model.DimExpense, error) {
	var item model.DimExpense

	query := `SELECT
		expense_sk,
		expense_id,
		COALESCE(expense_name, ''),
		COALESCE(effective_from, ''),
		COALESCE(effective_to, ''),
		COALESCE(is_current, 0)
	FROM dim_expense
	WHERE expense_sk = $1
	AND COALESCE(is_current, 1) = 1`

	err := r.db.QueryRow(query, id).Scan(
		&item.ExpenseSK,
		&item.ExpenseID,
		&item.ExpenseName,
		&item.EffectiveFrom,
		&item.EffectiveTo,
		&item.IsCurrent,
	)
	if err != nil {
		return model.DimExpense{}, fmt.Errorf("ERROR ViewByIdDimExpense | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdDimExpense | id: %q | found dim_expense: %+v\n", id, item)
	return item, nil
}

func (r *DimExpenseRepository) ViewAllDimExpense() ([]model.DimExpense, error) {
	query := `SELECT
		expense_sk,
		expense_id,
		COALESCE(expense_name, ''),
		COALESCE(effective_from, ''),
		COALESCE(effective_to, ''),
		COALESCE(is_current, 0)
	FROM dim_expense
	WHERE COALESCE(is_current, 1) = 1`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllDimExpense | query err: %w", err)
	}
	defer rows.Close()

	items := []model.DimExpense{}
	for rows.Next() {
		var item model.DimExpense
		err := rows.Scan(
			&item.ExpenseSK,
			&item.ExpenseID,
			&item.ExpenseName,
			&item.EffectiveFrom,
			&item.EffectiveTo,
			&item.IsCurrent,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllDimExpense | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllDimExpense | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllDimExpense | found %d dim_expense row(s)\n", len(items))
	return items, nil
}

func (r *DimExpenseRepository) CreateDimExpense(item model.DimExpense) (model.DimExpense, error) {
	if item.ExpenseSK == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(expense_sk), 0) + 1 FROM dim_expense").Scan(&item.ExpenseSK)
		if err != nil {
			return model.DimExpense{}, fmt.Errorf("ERROR CreateDimExpense | next sk err: %w", err)
		}
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.EffectiveFrom == "" {
		item.EffectiveFrom = now
	}
	item.IsCurrent = 1

	query := `INSERT INTO dim_expense (
		expense_sk,
		expense_id,
		expense_name,
		effective_from,
		effective_to,
		is_current
	) VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.db.Exec(
		query,
		item.ExpenseSK,
		item.ExpenseID,
		item.ExpenseName,
		item.EffectiveFrom,
		item.EffectiveTo,
		item.IsCurrent,
	)
	if err != nil {
		return model.DimExpense{}, fmt.Errorf("ERROR CreateDimExpense | expense_sk: %d | err: %w", item.ExpenseSK, err)
	}

	fmt.Printf("INFO CreateDimExpense | created dim_expense: %+v\n", item)
	return item, nil
}

func (r *DimExpenseRepository) UpdateByIdDimExpense(id string, item model.DimExpense) (model.DimExpense, error) {
	query := `UPDATE dim_expense
	SET expense_id = $1,
		expense_name = $2,
		effective_from = COALESCE(NULLIF($3, ''), effective_from),
		effective_to = $4
	WHERE expense_sk = $5 AND COALESCE(is_current, 1) = 1`

	result, err := r.db.Exec(
		query,
		item.ExpenseID,
		item.ExpenseName,
		item.EffectiveFrom,
		item.EffectiveTo,
		id,
	)
	if err != nil {
		return model.DimExpense{}, fmt.Errorf("ERROR UpdateByIdDimExpense | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.DimExpense{}, fmt.Errorf("ERROR UpdateByIdDimExpense | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.DimExpense{}, fmt.Errorf("ERROR UpdateByIdDimExpense | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdDimExpense(id)
	if err != nil {
		return model.DimExpense{}, fmt.Errorf("ERROR UpdateByIdDimExpense | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdDimExpense | id: %q | updated dim_expense: %+v\n", id, updatedItem)
	return updatedItem, nil
}

func (r *DimExpenseRepository) DeleteByIdDimExpense(id string, item model.DimExpense) (model.DimExpense, error) {
	effectiveTo := item.EffectiveTo
	if effectiveTo == "" {
		effectiveTo = time.Now().UTC().Format("2006-01-02 15:04:05")
	}

	query := `UPDATE dim_expense
	SET effective_to = $1,
		is_current = 0
	WHERE expense_sk = $2 AND COALESCE(is_current, 1) = 1`

	result, err := r.db.Exec(query, effectiveTo, id)
	if err != nil {
		return model.DimExpense{}, fmt.Errorf("ERROR DeleteByIdDimExpense | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.DimExpense{}, fmt.Errorf("ERROR DeleteByIdDimExpense | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.DimExpense{}, fmt.Errorf("ERROR DeleteByIdDimExpense | id: %q | err: %w", id, sql.ErrNoRows)
	}

	expiredItem, err := r.getByIdIncludeExpired(id)
	if err != nil {
		return model.DimExpense{}, fmt.Errorf("ERROR DeleteByIdDimExpense | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdDimExpense | id: %q | expired dim_expense: %+v\n", id, expiredItem)
	return expiredItem, nil
}

func (r *DimExpenseRepository) AmendByIdDimExpense(id string, item model.DimExpense) (model.DimExpense, error) {
	return r.UpdateByIdDimExpense(id, item)
}
