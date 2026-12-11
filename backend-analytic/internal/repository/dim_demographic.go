package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDemographicRepository for CRUD and amend operations on dim_demographic table
import (
	"database/sql"
	"fmt"

	"go-survey-analytic/internal/model"
)

type DimDemographicRepository struct {
	db *sql.DB
}

func NewDimDemographicRepository(db *sql.DB) *DimDemographicRepository {
	return &DimDemographicRepository{db: db}
}

func scanDimDemographicRow(scanner interface{ Scan(dest ...any) error }) (model.DimDemographic, error) {
	var item model.DimDemographic
	var educationID sql.NullInt64
	var incomeID sql.NullInt64

	err := scanner.Scan(
		&item.DemographicSK,
		&item.Gender,
		&educationID,
		&item.EducationName,
		&incomeID,
		&item.IncomeName,
	)
	if err != nil {
		return model.DimDemographic{}, err
	}
	if educationID.Valid {
		v := int(educationID.Int64)
		item.EducationID = &v
	}
	if incomeID.Valid {
		v := int(incomeID.Int64)
		item.IncomeID = &v
	}

	return item, nil
}

func (r *DimDemographicRepository) ViewByIdDimDemographic(id string) (model.DimDemographic, error) {
	query := `SELECT
		demographic_sk,
		COALESCE(gender, ''),
		education_id,
		COALESCE(education_name, ''),
		income_id,
		COALESCE(income_name, '')
	FROM dim_demographic
	WHERE demographic_sk = $1`

	item, err := scanDimDemographicRow(r.db.QueryRow(query, id))
	if err != nil {
		return model.DimDemographic{}, fmt.Errorf("ERROR ViewByIdDimDemographic | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdDimDemographic | id: %q | found dim_demographic: %+v\n", id, item)
	return item, nil
}

func (r *DimDemographicRepository) ViewAllDimDemographic() ([]model.DimDemographic, error) {
	query := `SELECT
		demographic_sk,
		COALESCE(gender, ''),
		education_id,
		COALESCE(education_name, ''),
		income_id,
		COALESCE(income_name, '')
	FROM dim_demographic
	ORDER BY demographic_sk ASC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllDimDemographic | query err: %w", err)
	}
	defer rows.Close()

	items := []model.DimDemographic{}
	for rows.Next() {
		item, err := scanDimDemographicRow(rows)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllDimDemographic | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllDimDemographic | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllDimDemographic | found %d dim_demographic row(s)\n", len(items))
	return items, nil
}

func (r *DimDemographicRepository) CreateDimDemographic(item model.DimDemographic) (model.DimDemographic, error) {
	if item.DemographicSK == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(demographic_sk), 0) + 1 FROM dim_demographic").Scan(&item.DemographicSK)
		if err != nil {
			return model.DimDemographic{}, fmt.Errorf("ERROR CreateDimDemographic | next sk err: %w", err)
		}
	}

	query := `INSERT INTO dim_demographic (
		demographic_sk,
		gender,
		education_id,
		education_name,
		income_id,
		income_name
	) VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.db.Exec(
		query,
		item.DemographicSK,
		item.Gender,
		item.EducationID,
		item.EducationName,
		item.IncomeID,
		item.IncomeName,
	)
	if err != nil {
		return model.DimDemographic{}, fmt.Errorf("ERROR CreateDimDemographic | demographic_sk: %d | err: %w", item.DemographicSK, err)
	}

	fmt.Printf("INFO CreateDimDemographic | created dim_demographic: %+v\n", item)
	return item, nil
}

func (r *DimDemographicRepository) UpdateByIdDimDemographic(id string, item model.DimDemographic) (model.DimDemographic, error) {
	query := `UPDATE dim_demographic
	SET gender = $1,
		education_id = $2,
		education_name = $3,
		income_id = $4,
		income_name = $5
	WHERE demographic_sk = $6`

	result, err := r.db.Exec(
		query,
		item.Gender,
		item.EducationID,
		item.EducationName,
		item.IncomeID,
		item.IncomeName,
		id,
	)
	if err != nil {
		return model.DimDemographic{}, fmt.Errorf("ERROR UpdateByIdDimDemographic | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.DimDemographic{}, fmt.Errorf("ERROR UpdateByIdDimDemographic | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.DimDemographic{}, fmt.Errorf("ERROR UpdateByIdDimDemographic | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdDimDemographic(id)
	if err != nil {
		return model.DimDemographic{}, fmt.Errorf("ERROR UpdateByIdDimDemographic | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdDimDemographic | id: %q | updated dim_demographic: %+v\n", id, updatedItem)
	return updatedItem, nil
}

func (r *DimDemographicRepository) DeleteByIdDimDemographic(id string) (model.DimDemographic, error) {
	existing, err := r.ViewByIdDimDemographic(id)
	if err != nil {
		return model.DimDemographic{}, err
	}

	result, err := r.db.Exec(`DELETE FROM dim_demographic WHERE demographic_sk = $1`, id)
	if err != nil {
		return model.DimDemographic{}, fmt.Errorf("ERROR DeleteByIdDimDemographic | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.DimDemographic{}, fmt.Errorf("ERROR DeleteByIdDimDemographic | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.DimDemographic{}, fmt.Errorf("ERROR DeleteByIdDimDemographic | id: %q | err: %w", id, sql.ErrNoRows)
	}

	fmt.Printf("INFO DeleteByIdDimDemographic | id: %q | deleted dim_demographic: %+v\n", id, existing)
	return existing, nil
}

func (r *DimDemographicRepository) AmendByIdDimDemographic(id string, item model.DimDemographic) (model.DimDemographic, error) {
	return r.UpdateByIdDimDemographic(id, item)
}
