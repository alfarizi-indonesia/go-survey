package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeExpenseTransactionsRepository for CRUD and amend operations on cube_expense_transactions table
import (
	"database/sql"
	"fmt"

	"go-survey-analytic/internal/model"
)

type CubeExpenseTransactionsRepository struct {
	db *sql.DB
}

func NewCubeExpenseTransactionsRepository(db *sql.DB) *CubeExpenseTransactionsRepository {
	return &CubeExpenseTransactionsRepository{db: db}
}

func (r *CubeExpenseTransactionsRepository) ViewByIdCubeExpenseTransactions(id string) (model.CubeExpenseTransaction, error) {
	var item model.CubeExpenseTransaction

	query := `SELECT
		month_date_key,
		year_month,
		region_sk,
		COALESCE(region_name, ''),
		expense_sk,
		COALESCE(expense_name, ''),
		demographic_sk,
		COALESCE(gender, ''),
		COALESCE(education_name, ''),
		COALESCE(income_name, ''),
		COALESCE(avg_amount, 0),
		COALESCE(min_amount, 0),
		COALESCE(max_amount, 0),
		COALESCE(response_total, 0)
	FROM cube_expense_transactions
	WHERE year_month = $1
	LIMIT 1`

	err := r.db.QueryRow(query, id).Scan(
		&item.MonthDateKey,
		&item.YearMonth,
		&item.RegionSK,
		&item.RegionName,
		&item.ExpenseSK,
		&item.ExpenseName,
		&item.DemographicSK,
		&item.Gender,
		&item.EducationName,
		&item.IncomeName,
		&item.AvgAmount,
		&item.MinAmount,
		&item.MaxAmount,
		&item.ResponseTotal,
	)
	if err != nil {
		return model.CubeExpenseTransaction{}, fmt.Errorf("ERROR ViewByIdCubeExpenseTransactions | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdCubeExpenseTransactions | id: %q | found cube_expense_transactions: %+v\n", id, item)
	return item, nil
}

func (r *CubeExpenseTransactionsRepository) ViewAllCubeExpenseTransactions() ([]model.CubeExpenseTransaction, error) {
	query := `SELECT
		month_date_key,
		year_month,
		region_sk,
		COALESCE(region_name, ''),
		expense_sk,
		COALESCE(expense_name, ''),
		demographic_sk,
		COALESCE(gender, ''),
		COALESCE(education_name, ''),
		COALESCE(income_name, ''),
		COALESCE(avg_amount, 0),
		COALESCE(min_amount, 0),
		COALESCE(max_amount, 0),
		COALESCE(response_total, 0)
	FROM cube_expense_transactions
	ORDER BY year_month DESC, region_sk ASC, expense_sk ASC, demographic_sk ASC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllCubeExpenseTransactions | query err: %w", err)
	}
	defer rows.Close()

	items := []model.CubeExpenseTransaction{}
	for rows.Next() {
		var item model.CubeExpenseTransaction
		err := rows.Scan(
			&item.MonthDateKey,
			&item.YearMonth,
			&item.RegionSK,
			&item.RegionName,
			&item.ExpenseSK,
			&item.ExpenseName,
			&item.DemographicSK,
			&item.Gender,
			&item.EducationName,
			&item.IncomeName,
			&item.AvgAmount,
			&item.MinAmount,
			&item.MaxAmount,
			&item.ResponseTotal,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllCubeExpenseTransactions | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllCubeExpenseTransactions | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllCubeExpenseTransactions | found %d cube_expense_transactions row(s)\n", len(items))
	return items, nil
}

func (r *CubeExpenseTransactionsRepository) CreateCubeExpenseTransactions(item model.CubeExpenseTransaction) (model.CubeExpenseTransaction, error) {
	query := `INSERT INTO cube_expense_transactions (
		month_date_key,
		year_month,
		region_sk,
		region_name,
		expense_sk,
		expense_name,
		demographic_sk,
		gender,
		education_name,
		income_name,
		avg_amount,
		min_amount,
		max_amount,
		response_total
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`

	_, err := r.db.Exec(
		query,
		item.MonthDateKey,
		item.YearMonth,
		item.RegionSK,
		item.RegionName,
		item.ExpenseSK,
		item.ExpenseName,
		item.DemographicSK,
		item.Gender,
		item.EducationName,
		item.IncomeName,
		item.AvgAmount,
		item.MinAmount,
		item.MaxAmount,
		item.ResponseTotal,
	)
	if err != nil {
		return model.CubeExpenseTransaction{}, fmt.Errorf("ERROR CreateCubeExpenseTransactions | year_month: %d | err: %w", item.YearMonth, err)
	}

	fmt.Printf("INFO CreateCubeExpenseTransactions | created cube_expense_transactions: %+v\n", item)
	return item, nil
}

func (r *CubeExpenseTransactionsRepository) UpdateByIdCubeExpenseTransactions(id string, item model.CubeExpenseTransaction) (model.CubeExpenseTransaction, error) {
	var result sql.Result
	var err error
	if item.RegionSK != 0 && item.ExpenseSK != 0 && item.DemographicSK != 0 {
		query := `UPDATE cube_expense_transactions
		SET month_date_key = $1,
			region_name = $2,
			expense_name = $3,
			gender = $4,
			education_name = $5,
			income_name = $6,
			avg_amount = $7,
			min_amount = $8,
			max_amount = $9,
			response_total = $10
		WHERE year_month = $11 AND region_sk = $12 AND expense_sk = $13 AND demographic_sk = $14`
		result, err = r.db.Exec(
			query,
			item.MonthDateKey,
			item.RegionName,
			item.ExpenseName,
			item.Gender,
			item.EducationName,
			item.IncomeName,
			item.AvgAmount,
			item.MinAmount,
			item.MaxAmount,
			item.ResponseTotal,
			id,
			item.RegionSK,
			item.ExpenseSK,
			item.DemographicSK,
		)
	} else {
		query := `UPDATE cube_expense_transactions
		SET month_date_key = $1,
			region_name = $2,
			expense_name = $3,
			gender = $4,
			education_name = $5,
			income_name = $6,
			avg_amount = $7,
			min_amount = $8,
			max_amount = $9,
			response_total = $10
		WHERE year_month = $11`
		result, err = r.db.Exec(
			query,
			item.MonthDateKey,
			item.RegionName,
			item.ExpenseName,
			item.Gender,
			item.EducationName,
			item.IncomeName,
			item.AvgAmount,
			item.MinAmount,
			item.MaxAmount,
			item.ResponseTotal,
			id,
		)
	}
	if err != nil {
		return model.CubeExpenseTransaction{}, fmt.Errorf("ERROR UpdateByIdCubeExpenseTransactions | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.CubeExpenseTransaction{}, fmt.Errorf("ERROR UpdateByIdCubeExpenseTransactions | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.CubeExpenseTransaction{}, fmt.Errorf("ERROR UpdateByIdCubeExpenseTransactions | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdCubeExpenseTransactions(id)
	if err != nil {
		return model.CubeExpenseTransaction{}, fmt.Errorf("ERROR UpdateByIdCubeExpenseTransactions | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdCubeExpenseTransactions | id: %q | updated cube_expense_transactions: %+v\n", id, updatedItem)
	return updatedItem, nil
}

func (r *CubeExpenseTransactionsRepository) DeleteByIdCubeExpenseTransactions(id string, item model.CubeExpenseTransaction) (model.CubeExpenseTransaction, error) {
	existing, err := r.ViewByIdCubeExpenseTransactions(id)
	if err != nil {
		return model.CubeExpenseTransaction{}, err
	}

	var result sql.Result
	if item.RegionSK != 0 && item.ExpenseSK != 0 && item.DemographicSK != 0 {
		result, err = r.db.Exec(
			`DELETE FROM cube_expense_transactions WHERE year_month = $1 AND region_sk = $2 AND expense_sk = $3 AND demographic_sk = $4`,
			id, item.RegionSK, item.ExpenseSK, item.DemographicSK,
		)
	} else {
		result, err = r.db.Exec(`DELETE FROM cube_expense_transactions WHERE year_month = $1`, id)
	}
	if err != nil {
		return model.CubeExpenseTransaction{}, fmt.Errorf("ERROR DeleteByIdCubeExpenseTransactions | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.CubeExpenseTransaction{}, fmt.Errorf("ERROR DeleteByIdCubeExpenseTransactions | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.CubeExpenseTransaction{}, fmt.Errorf("ERROR DeleteByIdCubeExpenseTransactions | id: %q | err: %w", id, sql.ErrNoRows)
	}

	fmt.Printf("INFO DeleteByIdCubeExpenseTransactions | id: %q | deleted cube_expense_transactions: %+v\n", id, existing)
	return existing, nil
}

func (r *CubeExpenseTransactionsRepository) AmendByIdCubeExpenseTransactions(id string, item model.CubeExpenseTransaction) (model.CubeExpenseTransaction, error) {
	return r.UpdateByIdCubeExpenseTransactions(id, item)
}
