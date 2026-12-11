package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimCommodityRepository for CRUD, SCD2 expire, and amend operations on dim_commodity table
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey-analytic/internal/model"
)

type DimCommodityRepository struct {
	db *sql.DB
}

func NewDimCommodityRepository(db *sql.DB) *DimCommodityRepository {
	return &DimCommodityRepository{db: db}
}

func (r *DimCommodityRepository) getByIdIncludeExpired(id string) (model.DimCommodity, error) {
	var item model.DimCommodity

	query := `SELECT
		commodity_sk,
		commodity_id,
		COALESCE(commodity_name, ''),
		COALESCE(effective_from, ''),
		COALESCE(effective_to, ''),
		COALESCE(is_current, 0)
	FROM dim_commodity
	WHERE commodity_sk = $1`

	err := r.db.QueryRow(query, id).Scan(
		&item.CommoditySK,
		&item.CommodityID,
		&item.CommodityName,
		&item.EffectiveFrom,
		&item.EffectiveTo,
		&item.IsCurrent,
	)
	if err != nil {
		return model.DimCommodity{}, err
	}

	return item, nil
}

func (r *DimCommodityRepository) ViewByIdDimCommodity(id string) (model.DimCommodity, error) {
	var item model.DimCommodity

	query := `SELECT
		commodity_sk,
		commodity_id,
		COALESCE(commodity_name, ''),
		COALESCE(effective_from, ''),
		COALESCE(effective_to, ''),
		COALESCE(is_current, 0)
	FROM dim_commodity
	WHERE commodity_sk = $1
	AND COALESCE(is_current, 1) = 1`

	err := r.db.QueryRow(query, id).Scan(
		&item.CommoditySK,
		&item.CommodityID,
		&item.CommodityName,
		&item.EffectiveFrom,
		&item.EffectiveTo,
		&item.IsCurrent,
	)
	if err != nil {
		return model.DimCommodity{}, fmt.Errorf("ERROR ViewByIdDimCommodity | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdDimCommodity | id: %q | found dim_commodity: %+v\n", id, item)
	return item, nil
}

func (r *DimCommodityRepository) ViewAllDimCommodity() ([]model.DimCommodity, error) {
	query := `SELECT
		commodity_sk,
		commodity_id,
		COALESCE(commodity_name, ''),
		COALESCE(effective_from, ''),
		COALESCE(effective_to, ''),
		COALESCE(is_current, 0)
	FROM dim_commodity
	WHERE COALESCE(is_current, 1) = 1`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllDimCommodity | query err: %w", err)
	}
	defer rows.Close()

	items := []model.DimCommodity{}
	for rows.Next() {
		var item model.DimCommodity
		err := rows.Scan(
			&item.CommoditySK,
			&item.CommodityID,
			&item.CommodityName,
			&item.EffectiveFrom,
			&item.EffectiveTo,
			&item.IsCurrent,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllDimCommodity | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllDimCommodity | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllDimCommodity | found %d dim_commodity row(s)\n", len(items))
	return items, nil
}

func (r *DimCommodityRepository) CreateDimCommodity(item model.DimCommodity) (model.DimCommodity, error) {
	if item.CommoditySK == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(commodity_sk), 0) + 1 FROM dim_commodity").Scan(&item.CommoditySK)
		if err != nil {
			return model.DimCommodity{}, fmt.Errorf("ERROR CreateDimCommodity | next sk err: %w", err)
		}
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.EffectiveFrom == "" {
		item.EffectiveFrom = now
	}
	item.IsCurrent = 1

	query := `INSERT INTO dim_commodity (
		commodity_sk,
		commodity_id,
		commodity_name,
		effective_from,
		effective_to,
		is_current
	) VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.db.Exec(
		query,
		item.CommoditySK,
		item.CommodityID,
		item.CommodityName,
		item.EffectiveFrom,
		item.EffectiveTo,
		item.IsCurrent,
	)
	if err != nil {
		return model.DimCommodity{}, fmt.Errorf("ERROR CreateDimCommodity | commodity_sk: %d | err: %w", item.CommoditySK, err)
	}

	fmt.Printf("INFO CreateDimCommodity | created dim_commodity: %+v\n", item)
	return item, nil
}

func (r *DimCommodityRepository) UpdateByIdDimCommodity(id string, item model.DimCommodity) (model.DimCommodity, error) {
	query := `UPDATE dim_commodity
	SET commodity_id = $1,
		commodity_name = $2,
		effective_from = COALESCE(NULLIF($3, ''), effective_from),
		effective_to = $4
	WHERE commodity_sk = $5 AND COALESCE(is_current, 1) = 1`

	result, err := r.db.Exec(
		query,
		item.CommodityID,
		item.CommodityName,
		item.EffectiveFrom,
		item.EffectiveTo,
		id,
	)
	if err != nil {
		return model.DimCommodity{}, fmt.Errorf("ERROR UpdateByIdDimCommodity | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.DimCommodity{}, fmt.Errorf("ERROR UpdateByIdDimCommodity | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.DimCommodity{}, fmt.Errorf("ERROR UpdateByIdDimCommodity | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdDimCommodity(id)
	if err != nil {
		return model.DimCommodity{}, fmt.Errorf("ERROR UpdateByIdDimCommodity | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdDimCommodity | id: %q | updated dim_commodity: %+v\n", id, updatedItem)
	return updatedItem, nil
}

func (r *DimCommodityRepository) DeleteByIdDimCommodity(id string, item model.DimCommodity) (model.DimCommodity, error) {
	effectiveTo := item.EffectiveTo
	if effectiveTo == "" {
		effectiveTo = time.Now().UTC().Format("2006-01-02 15:04:05")
	}

	query := `UPDATE dim_commodity
	SET effective_to = $1,
		is_current = 0
	WHERE commodity_sk = $2 AND COALESCE(is_current, 1) = 1`

	result, err := r.db.Exec(query, effectiveTo, id)
	if err != nil {
		return model.DimCommodity{}, fmt.Errorf("ERROR DeleteByIdDimCommodity | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.DimCommodity{}, fmt.Errorf("ERROR DeleteByIdDimCommodity | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.DimCommodity{}, fmt.Errorf("ERROR DeleteByIdDimCommodity | id: %q | err: %w", id, sql.ErrNoRows)
	}

	expiredItem, err := r.getByIdIncludeExpired(id)
	if err != nil {
		return model.DimCommodity{}, fmt.Errorf("ERROR DeleteByIdDimCommodity | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdDimCommodity | id: %q | expired dim_commodity: %+v\n", id, expiredItem)
	return expiredItem, nil
}

func (r *DimCommodityRepository) AmendByIdDimCommodity(id string, item model.DimCommodity) (model.DimCommodity, error) {
	return r.UpdateByIdDimCommodity(id, item)
}
