package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDateRepository for CRUD and amend operations on dim_date table
import (
	"database/sql"
	"fmt"

	"go-survey-analytic/internal/model"
)

type DimDateRepository struct {
	db *sql.DB
}

func NewDimDateRepository(db *sql.DB) *DimDateRepository {
	return &DimDateRepository{db: db}
}

func (r *DimDateRepository) ViewByIdDimDate(id string) (model.DimDate, error) {
	var item model.DimDate

	query := `SELECT
		date_key,
		date_full,
		day,
		month,
		COALESCE(month_name, ''),
		quarter,
		year
	FROM dim_date
	WHERE date_key = $1`

	err := r.db.QueryRow(query, id).Scan(
		&item.DateKey,
		&item.DateFull,
		&item.Day,
		&item.Month,
		&item.MonthName,
		&item.Quarter,
		&item.Year,
	)
	if err != nil {
		return model.DimDate{}, fmt.Errorf("ERROR ViewByIdDimDate | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdDimDate | id: %q | found dim_date: %+v\n", id, item)
	return item, nil
}

func (r *DimDateRepository) ViewAllDimDate() ([]model.DimDate, error) {
	query := `SELECT
		date_key,
		date_full,
		day,
		month,
		COALESCE(month_name, ''),
		quarter,
		year
	FROM dim_date
	ORDER BY date_key ASC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllDimDate | query err: %w", err)
	}
	defer rows.Close()

	items := []model.DimDate{}
	for rows.Next() {
		var item model.DimDate
		err := rows.Scan(
			&item.DateKey,
			&item.DateFull,
			&item.Day,
			&item.Month,
			&item.MonthName,
			&item.Quarter,
			&item.Year,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllDimDate | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllDimDate | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllDimDate | found %d dim_date row(s)\n", len(items))
	return items, nil
}

func (r *DimDateRepository) CreateDimDate(item model.DimDate) (model.DimDate, error) {
	query := `INSERT INTO dim_date (
		date_key,
		date_full,
		day,
		month,
		month_name,
		quarter,
		year
	) VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.Exec(
		query,
		item.DateKey,
		item.DateFull,
		item.Day,
		item.Month,
		item.MonthName,
		item.Quarter,
		item.Year,
	)
	if err != nil {
		return model.DimDate{}, fmt.Errorf("ERROR CreateDimDate | date_key: %d | err: %w", item.DateKey, err)
	}

	fmt.Printf("INFO CreateDimDate | created dim_date: %+v\n", item)
	return item, nil
}

func (r *DimDateRepository) UpdateByIdDimDate(id string, item model.DimDate) (model.DimDate, error) {
	query := `UPDATE dim_date
	SET date_full = $1,
		day = $2,
		month = $3,
		month_name = $4,
		quarter = $5,
		year = $6
	WHERE date_key = $7`

	result, err := r.db.Exec(
		query,
		item.DateFull,
		item.Day,
		item.Month,
		item.MonthName,
		item.Quarter,
		item.Year,
		id,
	)
	if err != nil {
		return model.DimDate{}, fmt.Errorf("ERROR UpdateByIdDimDate | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.DimDate{}, fmt.Errorf("ERROR UpdateByIdDimDate | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.DimDate{}, fmt.Errorf("ERROR UpdateByIdDimDate | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdDimDate(id)
	if err != nil {
		return model.DimDate{}, fmt.Errorf("ERROR UpdateByIdDimDate | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdDimDate | id: %q | updated dim_date: %+v\n", id, updatedItem)
	return updatedItem, nil
}

func (r *DimDateRepository) DeleteByIdDimDate(id string) (model.DimDate, error) {
	existing, err := r.ViewByIdDimDate(id)
	if err != nil {
		return model.DimDate{}, err
	}

	result, err := r.db.Exec(`DELETE FROM dim_date WHERE date_key = $1`, id)
	if err != nil {
		return model.DimDate{}, fmt.Errorf("ERROR DeleteByIdDimDate | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.DimDate{}, fmt.Errorf("ERROR DeleteByIdDimDate | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.DimDate{}, fmt.Errorf("ERROR DeleteByIdDimDate | id: %q | err: %w", id, sql.ErrNoRows)
	}

	fmt.Printf("INFO DeleteByIdDimDate | id: %q | deleted dim_date: %+v\n", id, existing)
	return existing, nil
}

func (r *DimDateRepository) AmendByIdDimDate(id string, item model.DimDate) (model.DimDate, error) {
	return r.UpdateByIdDimDate(id, item)
}
