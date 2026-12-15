package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create RegionsRepository for CRUD, soft-delete, and amend operations on regions table
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add audit_logs trailing record insertion for Create, Update, Delete, and Amend in RegionsRepository
import (
	"database/sql"
	"fmt"
	"time"

	"go-survey/internal/model"
)

type RegionsRepository struct {
	db *sql.DB
}

func NewRegionsRepository(db *sql.DB) *RegionsRepository {
	return &RegionsRepository{db: db}
}

func (r *RegionsRepository) getByIdIncludeDeleted(id string) (model.Region, error) {
	var item model.Region

	query := `SELECT
		region_id,
		COALESCE(name, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM regions
	WHERE region_id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&item.RegionID,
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
		return model.Region{}, err
	}

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewByIdRegions method to query active Region by region_id
func (r *RegionsRepository) ViewByIdRegions(id string) (model.Region, error) {
	var item model.Region

	query := `SELECT
		region_id,
		COALESCE(name, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM regions
	WHERE region_id = $1
	AND COALESCE(is_deleted, 0) = 0`

	err := r.db.QueryRow(query, id).Scan(
		&item.RegionID,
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
		return model.Region{}, fmt.Errorf("ERROR ViewByIdRegions | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdRegions | id: %q | found region: %+v\n", id, item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add ViewAllRegions method to query all active Regions
func (r *RegionsRepository) ViewAllRegions() ([]model.Region, error) {
	query := `SELECT
		region_id,
		COALESCE(name, ''),
		COALESCE(created_at, ''),
		COALESCE(created_by, ''),
		COALESCE(updated_at, ''),
		COALESCE(updated_by, ''),
		COALESCE(deleted_at, ''),
		COALESCE(deleted_by, ''),
		COALESCE(is_deleted, 0)
	FROM regions
	WHERE COALESCE(is_deleted, 0) = 0`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllRegions | query err: %w", err)
	}
	defer rows.Close()

	items := []model.Region{}
	for rows.Next() {
		var item model.Region
		err := rows.Scan(
			&item.RegionID,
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
			return nil, fmt.Errorf("ERROR ViewAllRegions | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllRegions | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllRegions | found %d region(s)\n", len(items))

	return items, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add CreateRegions method to insert Region into regions table
func (r *RegionsRepository) CreateRegions(item model.Region) (model.Region, error) {
	if item.RegionID == 0 {
		err := r.db.QueryRow("SELECT COALESCE(MAX(region_id), 0) + 1 FROM regions").Scan(&item.RegionID)
		if err != nil {
			return model.Region{}, fmt.Errorf("ERROR CreateRegions | next id err: %w", err)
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

	query := `INSERT INTO regions (
		region_id,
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
		item.RegionID,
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
		return model.Region{}, fmt.Errorf("ERROR CreateRegions | region_id: %d | err: %w", item.RegionID, err)
	}

	if err := insertAuditTrail(r.db, "regions", item.RegionID, AuditActionCreate, "", nil, item, coalesceActor(item.CreatedBy, item.UpdatedBy)); err != nil {
		return model.Region{}, fmt.Errorf("ERROR CreateRegions | region_id: %d | audit err: %w", item.RegionID, err)
	}

	fmt.Printf("INFO CreateRegions | created region: %+v\n", item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add UpdateByIdRegions method to update Region by id in regions table
func (r *RegionsRepository) UpdateByIdRegions(id string, item model.Region) (model.Region, error) {
	oldItem, err := r.ViewByIdRegions(id)
	if err != nil {
		return model.Region{}, fmt.Errorf("ERROR UpdateByIdRegions | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE regions
	SET name = $1,
		updated_at = $2,
		updated_by = $3
	WHERE region_id = $4 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Region{}, fmt.Errorf("ERROR UpdateByIdRegions | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Region{}, fmt.Errorf("ERROR UpdateByIdRegions | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Region{}, fmt.Errorf("ERROR UpdateByIdRegions | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdRegions(id)
	if err != nil {
		return model.Region{}, fmt.Errorf("ERROR UpdateByIdRegions | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "regions", updatedItem.RegionID, AuditActionUpdate, "", oldItem, updatedItem, coalesceActor(updatedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Region{}, fmt.Errorf("ERROR UpdateByIdRegions | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdRegions | id: %q | updated region: %+v\n", id, updatedItem)

	return updatedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add DeleteByIdRegions method to soft-delete Region by id in regions table
func (r *RegionsRepository) DeleteByIdRegions(id string, item model.Region) (model.Region, error) {
	oldItem, err := r.ViewByIdRegions(id)
	if err != nil {
		return model.Region{}, fmt.Errorf("ERROR DeleteByIdRegions | id: %q | err: %w", id, err)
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

	query := `UPDATE regions
	SET updated_at = $1,
		updated_by = $2,
		deleted_at = $3,
		deleted_by = $4,
		is_deleted = 1
	WHERE region_id = $5 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		updatedAt,
		updatedBy,
		deletedAt,
		deletedBy,
		id,
	)
	if err != nil {
		return model.Region{}, fmt.Errorf("ERROR DeleteByIdRegions | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Region{}, fmt.Errorf("ERROR DeleteByIdRegions | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Region{}, fmt.Errorf("ERROR DeleteByIdRegions | id: %q | err: %w", id, sql.ErrNoRows)
	}

	deletedItem, err := r.getByIdIncludeDeleted(id)
	if err != nil {
		return model.Region{}, fmt.Errorf("ERROR DeleteByIdRegions | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "regions", deletedItem.RegionID, AuditActionDelete, "", oldItem, deletedItem, coalesceActor(deletedItem.UpdatedBy, deletedItem.DeletedBy)); err != nil {
		return model.Region{}, fmt.Errorf("ERROR DeleteByIdRegions | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO DeleteByIdRegions | id: %q | soft-deleted region: %+v\n", id, deletedItem)

	return deletedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add AmendByIdRegions method to amend Region by id in regions table
func (r *RegionsRepository) AmendByIdRegions(id string, item model.Region) (model.Region, error) {
	oldItem, err := r.ViewByIdRegions(id)
	if err != nil {
		return model.Region{}, fmt.Errorf("ERROR AmendByIdRegions | id: %q | err: %w", id, err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}

	query := `UPDATE regions
	SET name = $1,
		updated_at = $2,
		updated_by = $3
	WHERE region_id = $4 AND COALESCE(is_deleted, 0) = 0`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.UpdatedAt,
		item.UpdatedBy,
		id,
	)
	if err != nil {
		return model.Region{}, fmt.Errorf("ERROR AmendByIdRegions | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Region{}, fmt.Errorf("ERROR AmendByIdRegions | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.Region{}, fmt.Errorf("ERROR AmendByIdRegions | id: %q | err: %w", id, sql.ErrNoRows)
	}

	amendedItem, err := r.ViewByIdRegions(id)
	if err != nil {
		return model.Region{}, fmt.Errorf("ERROR AmendByIdRegions | id: %q | fetch err: %w", id, err)
	}

	if err := insertAuditTrail(r.db, "regions", amendedItem.RegionID, AuditActionAmend, "", oldItem, amendedItem, coalesceActor(amendedItem.UpdatedBy, item.UpdatedBy)); err != nil {
		return model.Region{}, fmt.Errorf("ERROR AmendByIdRegions | id: %q | audit err: %w", id, err)
	}

	fmt.Printf("INFO AmendByIdRegions | id: %q | amended region: %+v\n", id, amendedItem)

	return amendedItem, nil
}
