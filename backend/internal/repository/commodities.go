package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create CommoditiesRepository for CRUD, soft-delete, and amend operations on commodities table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add audit_logs trailing record insertion for Create, Update, Delete, and Amend in CommoditiesRepository
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey/internal/model"
)

type CommoditiesRepository struct {
	db *sql.DB
}

func NewCommoditiesRepository(db *sql.DB) *CommoditiesRepository {
	return &CommoditiesRepository{db: db}
}

func (r *CommoditiesRepository) getByIdIncludeDeleted(id string) (model.Commodity, error) {
	var item model.Commodity

	query := `SELECT
		commodity_id,
		COALESCE(name, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM commodities
	WHERE commodity_id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&item.CommodityID,
		&item.Name,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
		&item.IsDeleted,
	)
	if err != nil {
		return model.Commodity{}, err
	}

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewByIdCommodities method to query active Commodity by commodity_id
func (r *CommoditiesRepository) ViewByIdCommodities(id string) (model.Commodity, error) {
	var item model.Commodity

	query := `SELECT
		commodity_id,
		COALESCE(name, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM commodities
	WHERE commodity_id = $1
	AND COALESCE(is_deleted, 0) = 0`

	err := r.db.QueryRow(query, id).Scan(
		&item.CommodityID,
		&item.Name,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.DeletedAt,
		&item.DeletedBy,
		&item.IsDeleted,
	)
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR ViewByIdCommodities | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdCommodities | id: %q | found commodity: %+v\n", id, item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewAllCommodities method to query all active Commodities
func (r *CommoditiesRepository) ViewAllCommodities() ([]model.Commodity, error) {
	query := `SELECT
		commodity_id,
		COALESCE(name, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM commodities
	WHERE COALESCE(is_deleted, 0) = 0`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllCommodities | query err: %w", err)
	}
	defer rows.Close()

	items := []model.Commodity{}
	for rows.Next() {
		var item model.Commodity
		err := rows.Scan(
			&item.CommodityID,
			&item.Name,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
			&item.DeletedAt,
			&item.DeletedBy,
			&item.IsDeleted,
		)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllCommodities | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllCommodities | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllCommodities | found %d commodity(s)\n", len(items))

	return items, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add CreateCommodities method to insert Commodity into commodities table
func (r *CommoditiesRepository) CreateCommodities(item model.Commodity) (model.Commodity, error) {
	if item.CommodityID == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(commodity_id), 0) + 1 FROM commodities").Scan(&item.CommodityID)
		if err != nil {
			return model.Commodity{}, fmt.Errorf("ERROR CreateCommodities | next id err: %w", err)
		}
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.CreatedAt == "" {
		item.CreatedAt = now
	}
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}
	item.IsDeleted = 0

	query := `INSERT INTO commodities (
		commodity_id,
		name,
		created_at,
		created_by,
		updated_at,
		updated_by,
		deleted_at,
		deleted_by,
		is_deleted
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := r.db.Exec(
		query,
		item.CommodityID,
		item.Name,
		item.CreatedAt,
		item.CreatedBy,
		item.UpdatedAt,
		item.UpdatedBy,
		item.DeletedAt,
		item.DeletedBy,
		item.IsDeleted,
	)
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR CreateCommodities | commodity_id: %d | err: %w", item.CommodityID, err)
	}

	if err := insertAuditTrail(r.db, "commodities", item.CommodityID, AuditActionCreate, "", nil, item, coalesceActor(item.CreatedBy, item.UpdatedBy)); err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR CreateCommodities | commodity_id: %d | audit err: %w", item.CommodityID, err)
	}

	fmt.Printf("INFO CreateCommodities | created commodity: %+v\n", item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add UpdateByIdCommodities method to update Commodity by id in commodities table
func (r *CommoditiesRepository) UpdateByIdCommodities(id string, item model.Commodity) (model.Commodity, error) {
	oldItem, err := r.ViewByIdCommodities(id)
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR UpdateByIdCommodities | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE commodities
	SET name = $1,
		updated_at = $2,
		updated_by = $3
	WHERE commodity_id = $4 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR UpdateByIdCommodities | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR UpdateByIdCommodities | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Commodity{}, fmt.Errorf("ERROR UpdateByIdCommodities | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdCommodities(id)
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR UpdateByIdCommodities | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "commodities", updatedItem.CommodityID, AuditActionUpdate, "", oldItem, updatedItem, coalesceActor(updatedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR UpdateByIdCommodities | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdCommodities | id: %q | updated commodity: %+v\n", id, updatedItem)

	return updatedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add DeleteByIdCommodities method to soft-delete Commodity by id in commodities table
func (r *CommoditiesRepository) DeleteByIdCommodities(id string, item model.Commodity) (model.Commodity, error) {
	oldItem, err := r.ViewByIdCommodities(id)
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR DeleteByIdCommodities | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	updatedAt := item.UpdatedAt
	if updatedAt == "" {
		updatedAt = now
	}
	deletedAt := item.DeletedAt
	if deletedAt == "" {
		deletedAt = updatedAt
	}
	updatedBy := item.UpdatedBy
	if updatedBy == "" {
		updatedBy = item.DeletedBy
	}
	deletedBy := item.DeletedBy
	if deletedBy == "" {
		deletedBy = updatedBy
	}

	query := `UPDATE commodities
	SET updated_at = $1,
		updated_by = $2,
		deleted_at = $3,
		deleted_by = $4,
		is_deleted = 1
	WHERE commodity_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		updatedAt,
		updatedBy,
		deletedAt,
		deletedBy,
		id,
	)
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR DeleteByIdCommodities | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR DeleteByIdCommodities | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Commodity{}, fmt.Errorf("ERROR DeleteByIdCommodities | id: %q | err: %w", id, sql.ErrNoRows)
	}

	deletedItem, err := r.getByIdIncludeDeleted(id)
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR DeleteByIdCommodities | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "commodities", deletedItem.CommodityID, AuditActionDelete, "", oldItem, deletedItem, coalesceActor(deletedItem.UpdatedBy, deletedItem.DeletedBy)); err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR DeleteByIdCommodities | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdCommodities | id: %q | soft-deleted commodity: %+v\n", id, deletedItem)

	return deletedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add AmendByIdCommodities method to amend Commodity by id in commodities table
func (r *CommoditiesRepository) AmendByIdCommodities(id string, item model.Commodity) (model.Commodity, error) {
	oldItem, err := r.ViewByIdCommodities(id)
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR AmendByIdCommodities | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE commodities
	SET name = $1,
		updated_at = $2,
		updated_by = $3
	WHERE commodity_id = $4 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR AmendByIdCommodities | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR AmendByIdCommodities | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Commodity{}, fmt.Errorf("ERROR AmendByIdCommodities | id: %q | err: %w", id, sql.ErrNoRows)
	}

	amendedItem, err := r.ViewByIdCommodities(id)
	if err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR AmendByIdCommodities | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "commodities", amendedItem.CommodityID, AuditActionAmend, "", oldItem, amendedItem, coalesceActor(amendedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Commodity{}, fmt.Errorf("ERROR AmendByIdCommodities | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO AmendByIdCommodities | id: %q | amended commodity: %+v\n", id, amendedItem)

	return amendedItem, nil
}
