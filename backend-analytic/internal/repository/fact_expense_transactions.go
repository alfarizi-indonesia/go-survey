package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactExpenseTransactionsRepository for CRUD and amend operations on fact_expense_transactions table
import (
	"database/sql"
	"fmt"

	"go-survey-analytic/internal/model"
)

type FactExpenseTransactionsRepository struct {
	db *sql.DB
}

func NewFactExpenseTransactionsRepository(db *sql.DB) *FactExpenseTransactionsRepository {
	return &FactExpenseTransactionsRepository{db: db}
}

func (r *FactExpenseTransactionsRepository) ViewByIdFactExpenseTransactions(id string) (model.FactExpenseTransaction, error) {
	var item model.FactExpenseTransaction

	query := `SELECT
		date_key,
		response_id,
		expense_sk,
		respondent_sk,
		region_sk,
		COALESCE(amount, 0),
		COALESCE(response_count, 1)
	FROM fact_expense_transactions
	WHERE response_id = $1
	LIMIT 1`

	err := r.db.QueryRow(query, id).Scan(
		&item.DateKey,
		&item.ResponseID,
		&item.ExpenseSK,
		&item.RespondentSK,
		&item.RegionSK,
		&item.Amount,
		&item.ResponseCount,
	)
	if err != nil {
		return model.FactExpenseTransaction{}, fmt.Errorf("ERROR ViewByIdFactExpenseTransactions | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdFactExpenseTransactions | id: %q | found fact_expense_transactions: %+v\n", id, item)
	return item, nil
}

func (r *FactExpenseTransactionsRepository) ViewAllFactExpenseTransactions() ([]model.FactExpenseTransaction, error) {
	query := `SELECT
		date_key,
		response_id,
		expense_sk,
		respondent_sk,
		region_sk,
		COALESCE(amount, 0),
		COALESCE(response_count, 1)
	FROM fact_expense_transactions
	ORDER BY date_key DESC, response_id ASC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllFactExpenseTransactions | query err: %w", err)
	}
	defer rows.Close()

	items := []model.FactExpenseTransaction{}
	for rows.Next() {
		var item model.FactExpenseTransaction
		err := rows.Scan(
			&item.DateKey,
			&item.ResponseID,
			&item.ExpenseSK,
			&item.RespondentSK,
			&item.RegionSK,
			&item.Amount,
			&item.ResponseCount,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllFactExpenseTransactions | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllFactExpenseTransactions | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllFactExpenseTransactions | found %d fact_expense_transactions row(s)\n", len(items))
	return items, nil
}

func (r *FactExpenseTransactionsRepository) CreateFactExpenseTransactions(item model.FactExpenseTransaction) (model.FactExpenseTransaction, error) {
	if item.ResponseCount == 0 {
		item.ResponseCount = 1
	}

	query := `INSERT INTO fact_expense_transactions (
		date_key,
		response_id,
		expense_sk,
		respondent_sk,
		region_sk,
		amount,
		response_count
	) VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.Exec(
		query,
		item.DateKey,
		item.ResponseID,
		item.ExpenseSK,
		item.RespondentSK,
		item.RegionSK,
		item.Amount,
		item.ResponseCount,
	)
	if err != nil {
		return model.FactExpenseTransaction{}, fmt.Errorf("ERROR CreateFactExpenseTransactions | response_id: %d | err: %w", item.ResponseID, err)
	}

	fmt.Printf("INFO CreateFactExpenseTransactions | created fact_expense_transactions: %+v\n", item)
	return item, nil
}

func (r *FactExpenseTransactionsRepository) UpdateByIdFactExpenseTransactions(id string, item model.FactExpenseTransaction) (model.FactExpenseTransaction, error) {
	if item.ResponseCount == 0 {
		item.ResponseCount = 1
	}

	var result sql.Result
	var err error
	if item.ExpenseSK != 0 {
		query := `UPDATE fact_expense_transactions
		SET date_key = $1,
			respondent_sk = $2,
			region_sk = $3,
			amount = $4,
			response_count = $5
		WHERE response_id = $6 AND expense_sk = $7`
		result, err = r.db.Exec(query, item.DateKey, item.RespondentSK, item.RegionSK, item.Amount, item.ResponseCount, id, item.ExpenseSK)
	} else {
		query := `UPDATE fact_expense_transactions
		SET date_key = $1,
			respondent_sk = $2,
			region_sk = $3,
			amount = $4,
			response_count = $5
		WHERE response_id = $6`
		result, err = r.db.Exec(query, item.DateKey, item.RespondentSK, item.RegionSK, item.Amount, item.ResponseCount, id)
	}
	if err != nil {
		return model.FactExpenseTransaction{}, fmt.Errorf("ERROR UpdateByIdFactExpenseTransactions | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.FactExpenseTransaction{}, fmt.Errorf("ERROR UpdateByIdFactExpenseTransactions | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.FactExpenseTransaction{}, fmt.Errorf("ERROR UpdateByIdFactExpenseTransactions | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdFactExpenseTransactions(id)
	if err != nil {
		return model.FactExpenseTransaction{}, fmt.Errorf("ERROR UpdateByIdFactExpenseTransactions | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdFactExpenseTransactions | id: %q | updated fact_expense_transactions: %+v\n", id, updatedItem)
	return updatedItem, nil
}

func (r *FactExpenseTransactionsRepository) DeleteByIdFactExpenseTransactions(id string, item model.FactExpenseTransaction) (model.FactExpenseTransaction, error) {
	existing, err := r.ViewByIdFactExpenseTransactions(id)
	if err != nil {
		return model.FactExpenseTransaction{}, err
	}

	var result sql.Result
	if item.ExpenseSK != 0 {
		result, err = r.db.Exec(`DELETE FROM fact_expense_transactions WHERE response_id = $1 AND expense_sk = $2`, id, item.ExpenseSK)
	} else {
		result, err = r.db.Exec(`DELETE FROM fact_expense_transactions WHERE response_id = $1`, id)
	}
	if err != nil {
		return model.FactExpenseTransaction{}, fmt.Errorf("ERROR DeleteByIdFactExpenseTransactions | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.FactExpenseTransaction{}, fmt.Errorf("ERROR DeleteByIdFactExpenseTransactions | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.FactExpenseTransaction{}, fmt.Errorf("ERROR DeleteByIdFactExpenseTransactions | id: %q | err: %w", id, sql.ErrNoRows)
	}

	fmt.Printf("INFO DeleteByIdFactExpenseTransactions | id: %q | deleted fact_expense_transactions: %+v\n", id, existing)
	return existing, nil
}

func (r *FactExpenseTransactionsRepository) AmendByIdFactExpenseTransactions(id string, item model.FactExpenseTransaction) (model.FactExpenseTransaction, error) {
	return r.UpdateByIdFactExpenseTransactions(id, item)
}
