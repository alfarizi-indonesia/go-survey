package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRespondentRepository for CRUD, SCD2 expire, and amend operations on dim_respondent table
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey-analytic/internal/model"
)

type DimRespondentRepository struct {
	db *sql.DB
}

func NewDimRespondentRepository(db *sql.DB) *DimRespondentRepository {
	return &DimRespondentRepository{db: db}
}

func scanDimRespondentRow(scanner interface{ Scan(dest ...any) error }) (model.DimRespondent, error) {
	var item model.DimRespondent
	var demographicSK sql.NullInt64

	err := scanner.Scan(
		&item.RespondentSK,
		&item.RespondentID,
		&item.RespondentName,
		&demographicSK,
		&item.EffectiveFrom,
		&item.EffectiveTo,
		&item.IsCurrent,
	)
	if err != nil {
		return model.DimRespondent{}, err
	}
	if demographicSK.Valid {
		v := int(demographicSK.Int64)
		item.DemographicSK = &v
	}

	return item, nil
}

func (r *DimRespondentRepository) getByIdIncludeExpired(id string) (model.DimRespondent, error) {
	query := `SELECT
		respondent_sk,
		respondent_id,
		COALESCE(respondent_name, ''),
		demographic_sk,
		COALESCE(effective_from, ''),
		COALESCE(effective_to, ''),
		COALESCE(is_current, 0)
	FROM dim_respondent
	WHERE respondent_sk = $1`

	return scanDimRespondentRow(r.db.QueryRow(query, id))
}

func (r *DimRespondentRepository) ViewByIdDimRespondent(id string) (model.DimRespondent, error) {
	query := `SELECT
		respondent_sk,
		respondent_id,
		COALESCE(respondent_name, ''),
		demographic_sk,
		COALESCE(effective_from, ''),
		COALESCE(effective_to, ''),
		COALESCE(is_current, 0)
	FROM dim_respondent
	WHERE respondent_sk = $1
	AND COALESCE(is_current, 1) = 1`

	item, err := scanDimRespondentRow(r.db.QueryRow(query, id))
	if err != nil {
		return model.DimRespondent{}, fmt.Errorf("ERROR ViewByIdDimRespondent | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdDimRespondent | id: %q | found dim_respondent: %+v\n", id, item)
	return item, nil
}

func (r *DimRespondentRepository) ViewAllDimRespondent() ([]model.DimRespondent, error) {
	query := `SELECT
		respondent_sk,
		respondent_id,
		COALESCE(respondent_name, ''),
		demographic_sk,
		COALESCE(effective_from, ''),
		COALESCE(effective_to, ''),
		COALESCE(is_current, 0)
	FROM dim_respondent
	WHERE COALESCE(is_current, 1) = 1`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllDimRespondent | query err: %w", err)
	}
	defer rows.Close()

	items := []model.DimRespondent{}
	for rows.Next() {
		item, err := scanDimRespondentRow(rows)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllDimRespondent | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllDimRespondent | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllDimRespondent | found %d dim_respondent row(s)\n", len(items))
	return items, nil
}

func (r *DimRespondentRepository) CreateDimRespondent(item model.DimRespondent) (model.DimRespondent, error) {
	if item.RespondentSK == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(respondent_sk), 0) + 1 FROM dim_respondent").Scan(&item.RespondentSK)
		if err != nil {
			return model.DimRespondent{}, fmt.Errorf("ERROR CreateDimRespondent | next sk err: %w", err)
		}
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.EffectiveFrom == "" {
		item.EffectiveFrom = now
	}
	item.IsCurrent = 1

	query := `INSERT INTO dim_respondent (
		respondent_sk,
		respondent_id,
		respondent_name,
		demographic_sk,
		effective_from,
		effective_to,
		is_current
	) VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.Exec(
		query,
		item.RespondentSK,
		item.RespondentID,
		item.RespondentName,
		item.DemographicSK,
		item.EffectiveFrom,
		item.EffectiveTo,
		item.IsCurrent,
	)
	if err != nil {
		return model.DimRespondent{}, fmt.Errorf("ERROR CreateDimRespondent | respondent_sk: %d | err: %w", item.RespondentSK, err)
	}

	fmt.Printf("INFO CreateDimRespondent | created dim_respondent: %+v\n", item)
	return item, nil
}

func (r *DimRespondentRepository) UpdateByIdDimRespondent(id string, item model.DimRespondent) (model.DimRespondent, error) {
	query := `UPDATE dim_respondent
	SET respondent_id = $1,
		respondent_name = $2,
		demographic_sk = $3,
		effective_from = COALESCE(NULLIF($4, ''), effective_from),
		effective_to = $5
	WHERE respondent_sk = $6 AND COALESCE(is_current, 1) = 1`

	result, err := r.db.Exec(
		query,
		item.RespondentID,
		item.RespondentName,
		item.DemographicSK,
		item.EffectiveFrom,
		item.EffectiveTo,
		id,
	)
	if err != nil {
		return model.DimRespondent{}, fmt.Errorf("ERROR UpdateByIdDimRespondent | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.DimRespondent{}, fmt.Errorf("ERROR UpdateByIdDimRespondent | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.DimRespondent{}, fmt.Errorf("ERROR UpdateByIdDimRespondent | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdDimRespondent(id)
	if err != nil {
		return model.DimRespondent{}, fmt.Errorf("ERROR UpdateByIdDimRespondent | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdDimRespondent | id: %q | updated dim_respondent: %+v\n", id, updatedItem)
	return updatedItem, nil
}

func (r *DimRespondentRepository) DeleteByIdDimRespondent(id string, item model.DimRespondent) (model.DimRespondent, error) {
	effectiveTo := item.EffectiveTo
	if effectiveTo == "" {
		effectiveTo = time.Now().UTC().Format("2006-01-02 15:04:05")
	}

	query := `UPDATE dim_respondent
	SET effective_to = $1,
		is_current = 0
	WHERE respondent_sk = $2 AND COALESCE(is_current, 1) = 1`

	result, err := r.db.Exec(query, effectiveTo, id)
	if err != nil {
		return model.DimRespondent{}, fmt.Errorf("ERROR DeleteByIdDimRespondent | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.DimRespondent{}, fmt.Errorf("ERROR DeleteByIdDimRespondent | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.DimRespondent{}, fmt.Errorf("ERROR DeleteByIdDimRespondent | id: %q | err: %w", id, sql.ErrNoRows)
	}

	expiredItem, err := r.getByIdIncludeExpired(id)
	if err != nil {
		return model.DimRespondent{}, fmt.Errorf("ERROR DeleteByIdDimRespondent | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdDimRespondent | id: %q | expired dim_respondent: %+v\n", id, expiredItem)
	return expiredItem, nil
}

func (r *DimRespondentRepository) AmendByIdDimRespondent(id string, item model.DimRespondent) (model.DimRespondent, error) {
	return r.UpdateByIdDimRespondent(id, item)
}
