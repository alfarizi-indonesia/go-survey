package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactCommodityPricesRepository for CRUD and amend operations on fact_commodity_prices table
import (
	"database/sql"
	"fmt"

	"go-survey-analytic/internal/model"
)

type FactCommodityPricesRepository struct {
	db *sql.DB
}

func NewFactCommodityPricesRepository(db *sql.DB) *FactCommodityPricesRepository {
	return &FactCommodityPricesRepository{db: db}
}

func (r *FactCommodityPricesRepository) ViewByIdFactCommodityPrices(id string) (model.FactCommodityPrice, error) {
	var item model.FactCommodityPrice

	query := `SELECT
		date_key,
		response_id,
		commodity_sk,
		respondent_sk,
		region_sk,
		COALESCE(price, 0),
		COALESCE(response_count, 1)
	FROM fact_commodity_prices
	WHERE response_id = $1
	LIMIT 1`

	err := r.db.QueryRow(query, id).Scan(
		&item.DateKey,
		&item.ResponseID,
		&item.CommoditySK,
		&item.RespondentSK,
		&item.RegionSK,
		&item.Price,
		&item.ResponseCount,
	)
	if err != nil {
		return model.FactCommodityPrice{}, fmt.Errorf("ERROR ViewByIdFactCommodityPrices | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdFactCommodityPrices | id: %q | found fact_commodity_prices: %+v\n", id, item)
	return item, nil
}

func (r *FactCommodityPricesRepository) ViewAllFactCommodityPrices() ([]model.FactCommodityPrice, error) {
	query := `SELECT
		date_key,
		response_id,
		commodity_sk,
		respondent_sk,
		region_sk,
		COALESCE(price, 0),
		COALESCE(response_count, 1)
	FROM fact_commodity_prices
	ORDER BY date_key DESC, response_id ASC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllFactCommodityPrices | query err: %w", err)
	}
	defer rows.Close()

	items := []model.FactCommodityPrice{}
	for rows.Next() {
		var item model.FactCommodityPrice
		err := rows.Scan(
			&item.DateKey,
			&item.ResponseID,
			&item.CommoditySK,
			&item.RespondentSK,
			&item.RegionSK,
			&item.Price,
			&item.ResponseCount,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllFactCommodityPrices | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllFactCommodityPrices | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllFactCommodityPrices | found %d fact_commodity_prices row(s)\n", len(items))
	return items, nil
}

func (r *FactCommodityPricesRepository) CreateFactCommodityPrices(item model.FactCommodityPrice) (model.FactCommodityPrice, error) {
	if item.ResponseCount == 0 {
		item.ResponseCount = 1
	}

	query := `INSERT INTO fact_commodity_prices (
		date_key,
		response_id,
		commodity_sk,
		respondent_sk,
		region_sk,
		price,
		response_count
	) VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.Exec(
		query,
		item.DateKey,
		item.ResponseID,
		item.CommoditySK,
		item.RespondentSK,
		item.RegionSK,
		item.Price,
		item.ResponseCount,
	)
	if err != nil {
		return model.FactCommodityPrice{}, fmt.Errorf("ERROR CreateFactCommodityPrices | response_id: %d | err: %w", item.ResponseID, err)
	}

	fmt.Printf("INFO CreateFactCommodityPrices | created fact_commodity_prices: %+v\n", item)
	return item, nil
}

func (r *FactCommodityPricesRepository) UpdateByIdFactCommodityPrices(id string, item model.FactCommodityPrice) (model.FactCommodityPrice, error) {
	if item.ResponseCount == 0 {
		item.ResponseCount = 1
	}

	var result sql.Result
	var err error
	if item.CommoditySK != 0 {
		query := `UPDATE fact_commodity_prices
		SET date_key = $1,
			respondent_sk = $2,
			region_sk = $3,
			price = $4,
			response_count = $5
		WHERE response_id = $6 AND commodity_sk = $7`
		result, err = r.db.Exec(query, item.DateKey, item.RespondentSK, item.RegionSK, item.Price, item.ResponseCount, id, item.CommoditySK)
	} else {
		query := `UPDATE fact_commodity_prices
		SET date_key = $1,
			respondent_sk = $2,
			region_sk = $3,
			price = $4,
			response_count = $5
		WHERE response_id = $6`
		result, err = r.db.Exec(query, item.DateKey, item.RespondentSK, item.RegionSK, item.Price, item.ResponseCount, id)
	}
	if err != nil {
		return model.FactCommodityPrice{}, fmt.Errorf("ERROR UpdateByIdFactCommodityPrices | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.FactCommodityPrice{}, fmt.Errorf("ERROR UpdateByIdFactCommodityPrices | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.FactCommodityPrice{}, fmt.Errorf("ERROR UpdateByIdFactCommodityPrices | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdFactCommodityPrices(id)
	if err != nil {
		return model.FactCommodityPrice{}, fmt.Errorf("ERROR UpdateByIdFactCommodityPrices | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdFactCommodityPrices | id: %q | updated fact_commodity_prices: %+v\n", id, updatedItem)
	return updatedItem, nil
}

func (r *FactCommodityPricesRepository) DeleteByIdFactCommodityPrices(id string, item model.FactCommodityPrice) (model.FactCommodityPrice, error) {
	existing, err := r.ViewByIdFactCommodityPrices(id)
	if err != nil {
		return model.FactCommodityPrice{}, err
	}

	var result sql.Result
	if item.CommoditySK != 0 {
		result, err = r.db.Exec(`DELETE FROM fact_commodity_prices WHERE response_id = $1 AND commodity_sk = $2`, id, item.CommoditySK)
	} else {
		result, err = r.db.Exec(`DELETE FROM fact_commodity_prices WHERE response_id = $1`, id)
	}
	if err != nil {
		return model.FactCommodityPrice{}, fmt.Errorf("ERROR DeleteByIdFactCommodityPrices | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.FactCommodityPrice{}, fmt.Errorf("ERROR DeleteByIdFactCommodityPrices | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.FactCommodityPrice{}, fmt.Errorf("ERROR DeleteByIdFactCommodityPrices | id: %q | err: %w", id, sql.ErrNoRows)
	}

	fmt.Printf("INFO DeleteByIdFactCommodityPrices | id: %q | deleted fact_commodity_prices: %+v\n", id, existing)
	return existing, nil
}

func (r *FactCommodityPricesRepository) AmendByIdFactCommodityPrices(id string, item model.FactCommodityPrice) (model.FactCommodityPrice, error) {
	return r.UpdateByIdFactCommodityPrices(id, item)
}
