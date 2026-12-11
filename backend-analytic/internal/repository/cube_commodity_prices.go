package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeCommodityPricesRepository for CRUD and amend operations on cube_commodity_prices table
import (
	"database/sql"
	"fmt"

	"go-survey-analytic/internal/model"
)

type CubeCommodityPricesRepository struct {
	db *sql.DB
}

func NewCubeCommodityPricesRepository(db *sql.DB) *CubeCommodityPricesRepository {
	return &CubeCommodityPricesRepository{db: db}
}

func (r *CubeCommodityPricesRepository) ViewByIdCubeCommodityPrices(id string) (model.CubeCommodityPrice, error) {
	var item model.CubeCommodityPrice

	query := `SELECT
		month_date_key,
		year_month,
		region_sk,
		COALESCE(region_name, ''),
		commodity_sk,
		COALESCE(commodity_name, ''),
		COALESCE(avg_price, 0),
		COALESCE(min_price, 0),
		COALESCE(max_price, 0),
		COALESCE(response_total, 0)
	FROM cube_commodity_prices
	WHERE year_month = $1
	LIMIT 1`

	err := r.db.QueryRow(query, id).Scan(
		&item.MonthDateKey,
		&item.YearMonth,
		&item.RegionSK,
		&item.RegionName,
		&item.CommoditySK,
		&item.CommodityName,
		&item.AvgPrice,
		&item.MinPrice,
		&item.MaxPrice,
		&item.ResponseTotal,
	)
	if err != nil {
		return model.CubeCommodityPrice{}, fmt.Errorf("ERROR ViewByIdCubeCommodityPrices | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdCubeCommodityPrices | id: %q | found cube_commodity_prices: %+v\n", id, item)
	return item, nil
}

func (r *CubeCommodityPricesRepository) ViewAllCubeCommodityPrices() ([]model.CubeCommodityPrice, error) {
	query := `SELECT
		month_date_key,
		year_month,
		region_sk,
		COALESCE(region_name, ''),
		commodity_sk,
		COALESCE(commodity_name, ''),
		COALESCE(avg_price, 0),
		COALESCE(min_price, 0),
		COALESCE(max_price, 0),
		COALESCE(response_total, 0)
	FROM cube_commodity_prices
	ORDER BY year_month DESC, region_sk ASC, commodity_sk ASC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllCubeCommodityPrices | query err: %w", err)
	}
	defer rows.Close()

	items := []model.CubeCommodityPrice{}
	for rows.Next() {
		var item model.CubeCommodityPrice
		err := rows.Scan(
			&item.MonthDateKey,
			&item.YearMonth,
			&item.RegionSK,
			&item.RegionName,
			&item.CommoditySK,
			&item.CommodityName,
			&item.AvgPrice,
			&item.MinPrice,
			&item.MaxPrice,
			&item.ResponseTotal,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllCubeCommodityPrices | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllCubeCommodityPrices | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllCubeCommodityPrices | found %d cube_commodity_prices row(s)\n", len(items))
	return items, nil
}

func (r *CubeCommodityPricesRepository) CreateCubeCommodityPrices(item model.CubeCommodityPrice) (model.CubeCommodityPrice, error) {
	query := `INSERT INTO cube_commodity_prices (
		month_date_key,
		year_month,
		region_sk,
		region_name,
		commodity_sk,
		commodity_name,
		avg_price,
		min_price,
		max_price,
		response_total
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := r.db.Exec(
		query,
		item.MonthDateKey,
		item.YearMonth,
		item.RegionSK,
		item.RegionName,
		item.CommoditySK,
		item.CommodityName,
		item.AvgPrice,
		item.MinPrice,
		item.MaxPrice,
		item.ResponseTotal,
	)
	if err != nil {
		return model.CubeCommodityPrice{}, fmt.Errorf("ERROR CreateCubeCommodityPrices | year_month: %d | err: %w", item.YearMonth, err)
	}

	fmt.Printf("INFO CreateCubeCommodityPrices | created cube_commodity_prices: %+v\n", item)
	return item, nil
}

func (r *CubeCommodityPricesRepository) UpdateByIdCubeCommodityPrices(id string, item model.CubeCommodityPrice) (model.CubeCommodityPrice, error) {
	var result sql.Result
	var err error
	if item.RegionSK != 0 && item.CommoditySK != 0 {
		query := `UPDATE cube_commodity_prices
		SET month_date_key = $1,
			region_name = $2,
			commodity_name = $3,
			avg_price = $4,
			min_price = $5,
			max_price = $6,
			response_total = $7
		WHERE year_month = $8 AND region_sk = $9 AND commodity_sk = $10`
		result, err = r.db.Exec(
			query,
			item.MonthDateKey,
			item.RegionName,
			item.CommodityName,
			item.AvgPrice,
			item.MinPrice,
			item.MaxPrice,
			item.ResponseTotal,
			id,
			item.RegionSK,
			item.CommoditySK,
		)
	} else {
		query := `UPDATE cube_commodity_prices
		SET month_date_key = $1,
			region_name = $2,
			commodity_name = $3,
			avg_price = $4,
			min_price = $5,
			max_price = $6,
			response_total = $7
		WHERE year_month = $8`
		result, err = r.db.Exec(
			query,
			item.MonthDateKey,
			item.RegionName,
			item.CommodityName,
			item.AvgPrice,
			item.MinPrice,
			item.MaxPrice,
			item.ResponseTotal,
			id,
		)
	}
	if err != nil {
		return model.CubeCommodityPrice{}, fmt.Errorf("ERROR UpdateByIdCubeCommodityPrices | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.CubeCommodityPrice{}, fmt.Errorf("ERROR UpdateByIdCubeCommodityPrices | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.CubeCommodityPrice{}, fmt.Errorf("ERROR UpdateByIdCubeCommodityPrices | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdCubeCommodityPrices(id)
	if err != nil {
		return model.CubeCommodityPrice{}, fmt.Errorf("ERROR UpdateByIdCubeCommodityPrices | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdCubeCommodityPrices | id: %q | updated cube_commodity_prices: %+v\n", id, updatedItem)
	return updatedItem, nil
}

func (r *CubeCommodityPricesRepository) DeleteByIdCubeCommodityPrices(id string, item model.CubeCommodityPrice) (model.CubeCommodityPrice, error) {
	existing, err := r.ViewByIdCubeCommodityPrices(id)
	if err != nil {
		return model.CubeCommodityPrice{}, err
	}

	var result sql.Result
	if item.RegionSK != 0 && item.CommoditySK != 0 {
		result, err = r.db.Exec(
			`DELETE FROM cube_commodity_prices WHERE year_month = $1 AND region_sk = $2 AND commodity_sk = $3`,
			id, item.RegionSK, item.CommoditySK,
		)
	} else {
		result, err = r.db.Exec(`DELETE FROM cube_commodity_prices WHERE year_month = $1`, id)
	}
	if err != nil {
		return model.CubeCommodityPrice{}, fmt.Errorf("ERROR DeleteByIdCubeCommodityPrices | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.CubeCommodityPrice{}, fmt.Errorf("ERROR DeleteByIdCubeCommodityPrices | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.CubeCommodityPrice{}, fmt.Errorf("ERROR DeleteByIdCubeCommodityPrices | id: %q | err: %w", id, sql.ErrNoRows)
	}

	fmt.Printf("INFO DeleteByIdCubeCommodityPrices | id: %q | deleted cube_commodity_prices: %+v\n", id, existing)
	return existing, nil
}

func (r *CubeCommodityPricesRepository) AmendByIdCubeCommodityPrices(id string, item model.CubeCommodityPrice) (model.CubeCommodityPrice, error) {
	return r.UpdateByIdCubeCommodityPrices(id, item)
}
