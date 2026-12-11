package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRegionRepository for CRUD, SCD2 expire, and amend operations on dim_region table
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey-analytic/internal/model"
)

type DimRegionRepository struct {
	db *sql.DB
}

func NewDimRegionRepository(db *sql.DB) *DimRegionRepository {
	return &DimRegionRepository{db: db}
}

func (r *DimRegionRepository) getByIdIncludeExpired(id string) (model.DimRegion, error) {
	var item model.DimRegion

	query := `SELECT
		region_sk,
		region_id,
		COALESCE(region_name, ''),
		COALESCE(effective_from, ''),
		COALESCE(effective_to, ''),
		COALESCE(is_current, 0)
	FROM dim_region
	WHERE region_sk = $1`

	err := r.db.QueryRow(query, id).Scan(
		&item.RegionSK,
		&item.RegionID,
		&item.RegionName,
		&item.EffectiveFrom,
		&item.EffectiveTo,
		&item.IsCurrent,
	)
	if err != nil {
		return model.DimRegion{}, err
	}

	return item, nil
}

func (r *DimRegionRepository) ViewByIdDimRegion(id string) (model.DimRegion, error) {
	var item model.DimRegion

	query := `SELECT
		region_sk,
		region_id,
		COALESCE(region_name, ''),
		COALESCE(effective_from, ''),
		COALESCE(effective_to, ''),
		COALESCE(is_current, 0)
	FROM dim_region
	WHERE region_sk = $1
	AND COALESCE(is_current, 1) = 1`

	err := r.db.QueryRow(query, id).Scan(
		&item.RegionSK,
		&item.RegionID,
		&item.RegionName,
		&item.EffectiveFrom,
		&item.EffectiveTo,
		&item.IsCurrent,
	)
	if err != nil {
		return model.DimRegion{}, fmt.Errorf("ERROR ViewByIdDimRegion | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdDimRegion | id: %q | found dim_region: %+v\n", id, item)
	return item, nil
}

func (r *DimRegionRepository) ViewAllDimRegion() ([]model.DimRegion, error) {
	query := `SELECT
		region_sk,
		region_id,
		COALESCE(region_name, ''),
		COALESCE(effective_from, ''),
		COALESCE(effective_to, ''),
		COALESCE(is_current, 0)
	FROM dim_region
	WHERE COALESCE(is_current, 1) = 1`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllDimRegion | query err: %w", err)
	}
	defer rows.Close()

	items := []model.DimRegion{}
	for rows.Next() {
		var item model.DimRegion
		err := rows.Scan(
			&item.RegionSK,
			&item.RegionID,
			&item.RegionName,
			&item.EffectiveFrom,
			&item.EffectiveTo,
			&item.IsCurrent,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllDimRegion | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllDimRegion | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllDimRegion | found %d dim_region row(s)\n", len(items))
	return items, nil
}

func (r *DimRegionRepository) CreateDimRegion(item model.DimRegion) (model.DimRegion, error) {
	if item.RegionSK == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(region_sk), 0) + 1 FROM dim_region").Scan(&item.RegionSK)
		if err != nil {
			return model.DimRegion{}, fmt.Errorf("ERROR CreateDimRegion | next sk err: %w", err)
		}
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.EffectiveFrom == "" {
		item.EffectiveFrom = now
	}
	item.IsCurrent = 1

	query := `INSERT INTO dim_region (
		region_sk,
		region_id,
		region_name,
		effective_from,
		effective_to,
		is_current
	) VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.db.Exec(
		query,
		item.RegionSK,
		item.RegionID,
		item.RegionName,
		item.EffectiveFrom,
		item.EffectiveTo,
		item.IsCurrent,
	)
	if err != nil {
		return model.DimRegion{}, fmt.Errorf("ERROR CreateDimRegion | region_sk: %d | err: %w", item.RegionSK, err)
	}

	fmt.Printf("INFO CreateDimRegion | created dim_region: %+v\n", item)
	return item, nil
}

func (r *DimRegionRepository) UpdateByIdDimRegion(id string, item model.DimRegion) (model.DimRegion, error) {
	query := `UPDATE dim_region
	SET region_id = $1,
		region_name = $2,
		effective_from = COALESCE(NULLIF($3, ''), effective_from),
		effective_to = $4
	WHERE region_sk = $5 AND COALESCE(is_current, 1) = 1`

	result, err := r.db.Exec(
		query,
		item.RegionID,
		item.RegionName,
		item.EffectiveFrom,
		item.EffectiveTo,
		id,
	)
	if err != nil {
		return model.DimRegion{}, fmt.Errorf("ERROR UpdateByIdDimRegion | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.DimRegion{}, fmt.Errorf("ERROR UpdateByIdDimRegion | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.DimRegion{}, fmt.Errorf("ERROR UpdateByIdDimRegion | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdDimRegion(id)
	if err != nil {
		return model.DimRegion{}, fmt.Errorf("ERROR UpdateByIdDimRegion | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdDimRegion | id: %q | updated dim_region: %+v\n", id, updatedItem)
	return updatedItem, nil
}

func (r *DimRegionRepository) DeleteByIdDimRegion(id string, item model.DimRegion) (model.DimRegion, error) {
	effectiveTo := item.EffectiveTo
	if effectiveTo == "" {
		effectiveTo = time.Now().UTC().Format("2006-01-02 15:04:05")
	}

	query := `UPDATE dim_region
	SET effective_to = $1,
		is_current = 0
	WHERE region_sk = $2 AND COALESCE(is_current, 1) = 1`

	result, err := r.db.Exec(query, effectiveTo, id)
	if err != nil {
		return model.DimRegion{}, fmt.Errorf("ERROR DeleteByIdDimRegion | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.DimRegion{}, fmt.Errorf("ERROR DeleteByIdDimRegion | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.DimRegion{}, fmt.Errorf("ERROR DeleteByIdDimRegion | id: %q | err: %w", id, sql.ErrNoRows)
	}

	expiredItem, err := r.getByIdIncludeExpired(id)
	if err != nil {
		return model.DimRegion{}, fmt.Errorf("ERROR DeleteByIdDimRegion | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdDimRegion | id: %q | expired dim_region: %+v\n", id, expiredItem)
	return expiredItem, nil
}

func (r *DimRegionRepository) AmendByIdDimRegion(id string, item model.DimRegion) (model.DimRegion, error) {
	return r.UpdateByIdDimRegion(id, item)
}
