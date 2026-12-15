package repository

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Create AuditLogsRepository and insertAuditTrail helper for audit_logs CRUD and automatic trailing audit logging
import (
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"go-survey/internal/model"
)

const (
	AuditActionCreate = 2
	AuditActionUpdate = 3
	AuditActionDelete = 4
	AuditActionAmend  = 5
)

type AuditLogsRepository struct {
	db *sql.DB
}

func NewAuditLogsRepository(db *sql.DB) *AuditLogsRepository {
	return &AuditLogsRepository{db: db}
}

func scanAuditLogRow(scanner interface{ Scan(dest ...any) error }) (model.AuditLog, error) {
	var item model.AuditLog
	var actionReason sql.NullString
	var oldValues sql.NullString
	var newValues sql.NullString
	var changedColumns sql.NullString

	err := scanner.Scan(
		&item.AuditID,
		&item.TableName,
		&item.RecordID,
		&item.ActionID,
		&actionReason,
		&oldValues,
		&newValues,
		&changedColumns,
		&item.UpdatedAt,
		&item.UpdatedBy,
		&item.OlapSynced,
	)
	if err != nil {
		return model.AuditLog{}, err
	}

	if actionReason.Valid {
		v := actionReason.String
		item.ActionReason = &v
	}
	if oldValues.Valid {
		v := oldValues.String
		item.OldValues = &v
	}
	if newValues.Valid {
		v := newValues.String
		item.NewValues = &v
	}
	if changedColumns.Valid {
		v := changedColumns.String
		item.ChangedColumns = &v
	}

	return item, nil
}

func coalesceActor(values ...string) string {
	for _, v := range values {
		trimmed := strings.TrimSpace(v)
		if trimmed != "" {
			return trimmed
		}
	}
	return "system"
}

func computeChangedColumns(oldBytes []byte, newBytes []byte) (*string, error) {
	if len(oldBytes) == 0 || len(newBytes) == 0 {
		return nil, nil
	}

	var oldMap map[string]any
	var newMap map[string]any
	if err := json.Unmarshal(oldBytes, &oldMap); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(newBytes, &newMap); err != nil {
		return nil, err
	}

	keysSet := make(map[string]struct{}, len(oldMap)+len(newMap))
	for k := range oldMap {
		keysSet[k] = struct{}{}
	}
	for k := range newMap {
		keysSet[k] = struct{}{}
	}

	changed := make([]string, 0)
	for k := range keysSet {
		oldVal, oldOk := oldMap[k]
		newVal, newOk := newMap[k]
		if oldOk != newOk || !reflect.DeepEqual(oldVal, newVal) {
			changed = append(changed, k)
		}
	}
	sort.Strings(changed)

	encoded, err := json.Marshal(changed)
	if err != nil {
		return nil, err
	}
	s := string(encoded)
	return &s, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add insertAuditTrail helper to record trailing audit_logs rows for Create, Update, Delete, and Amend operations
func insertAuditTrail(
	db *sql.DB,
	tableName string,
	recordID int,
	actionID int,
	actionReason string,
	oldRecord any,
	newRecord any,
	updatedBy string,
) error {
	var oldValues *string
	var oldBytes []byte
	if oldRecord != nil {
		b, err := json.Marshal(oldRecord)
		if err != nil {
			return fmt.Errorf("ERROR insertAuditTrail | marshal old_values err: %w", err)
		}
		oldBytes = b
		s := string(b)
		oldValues = &s
	}

	var newValues *string
	var newBytes []byte
	if newRecord != nil {
		b, err := json.Marshal(newRecord)
		if err != nil {
			return fmt.Errorf("ERROR insertAuditTrail | marshal new_values err: %w", err)
		}
		newBytes = b
		s := string(b)
		newValues = &s
	}

	var changedColumns *string
	if len(oldBytes) > 0 && len(newBytes) > 0 {
		cols, err := computeChangedColumns(oldBytes, newBytes)
		if err != nil {
			return fmt.Errorf("ERROR insertAuditTrail | compute changed_columns err: %w", err)
		}
		changedColumns = cols
	}

	var reasonPtr *string
	trimmedReason := strings.TrimSpace(actionReason)
	if actionID == AuditActionAmend && trimmedReason == "" {
		trimmedReason = "Record amended"
	}
	if trimmedReason != "" {
		reasonPtr = &trimmedReason
	}

	actor := coalesceActor(updatedBy)

	query := `INSERT INTO audit_logs (
		table_name,
		record_id,
		action_id,
		action_reason,
		old_values,
		new_values,
		changed_columns,
		updated_by,
		olap_synced
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 0)`

	_, err := db.Exec(
		query,
		tableName,
		recordID,
		actionID,
		reasonPtr,
		oldValues,
		newValues,
		changedColumns,
		actor,
	)
	if err != nil {
		return fmt.Errorf("ERROR insertAuditTrail | table: %s | record_id: %d | action_id: %d | err: %w", tableName, recordID, actionID, err)
	}

	return nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add ViewByIdAuditLogs method to query AuditLog by audit_id
func (r *AuditLogsRepository) ViewByIdAuditLogs(id string) (model.AuditLog, error) {
	query := `SELECT
		audit_id,
		table_name,
		record_id,
		action_id,
		action_reason,
		old_values,
		new_values,
		changed_columns,
		updated_at,
		updated_by,
		olap_synced
	FROM audit_logs
	WHERE audit_id = $1`

	item, err := scanAuditLogRow(r.db.QueryRow(query, id))
	if err != nil {
		return model.AuditLog{}, fmt.Errorf("ERROR ViewByIdAuditLogs | id: %q | err: %w", id, err)
	}

	fmt.Printf("INFO ViewByIdAuditLogs | id: %q | found audit_log: %+v\n", id, item)

	return item, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add ViewAllAuditLogs method to query all AuditLogs ordered by audit_id descending
func (r *AuditLogsRepository) ViewAllAuditLogs() ([]model.AuditLog, error) {
	query := `SELECT
		audit_id,
		table_name,
		record_id,
		action_id,
		action_reason,
		old_values,
		new_values,
		changed_columns,
		updated_at,
		updated_by,
		olap_synced
	FROM audit_logs
	ORDER BY audit_id DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ERROR ViewAllAuditLogs | query err: %w", err)
	}
	defer rows.Close()

	items := []model.AuditLog{}
	for rows.Next() {
		item, err := scanAuditLogRow(rows)
		if err != nil {
			return nil, fmt.Errorf("ERROR ViewAllAuditLogs | scan err: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ERROR ViewAllAuditLogs | rows err: %w", err)
	}

	fmt.Printf("INFO ViewAllAuditLogs | found %d audit_log(s)\n", len(items))

	return items, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add CreateAuditLogs method to insert AuditLog into audit_logs table
func (r *AuditLogsRepository) CreateAuditLogs(item model.AuditLog) (model.AuditLog, error) {
	if strings.TrimSpace(item.UpdatedAt) == "" {
		item.UpdatedAt = time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	}
	item.UpdatedBy = coalesceActor(item.UpdatedBy)

	query := `INSERT INTO audit_logs (
		table_name,
		record_id,
		action_id,
		action_reason,
		old_values,
		new_values,
		changed_columns,
		updated_at,
		updated_by,
		olap_synced
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	res, err := r.db.Exec(
		query,
		item.TableName,
		item.RecordID,
		item.ActionID,
		item.ActionReason,
		item.OldValues,
		item.NewValues,
		item.ChangedColumns,
		item.UpdatedAt,
		item.UpdatedBy,
		item.OlapSynced,
	)
	if err != nil {
		return model.AuditLog{}, fmt.Errorf("ERROR CreateAuditLogs | table: %s | record_id: %d | err: %w", item.TableName, item.RecordID, err)
	}

	lastID, err := res.LastInsertId()
	if err != nil {
		return model.AuditLog{}, fmt.Errorf("ERROR CreateAuditLogs | lastInsertId err: %w", err)
	}
	item.AuditID = int(lastID)

	created, err := r.ViewByIdAuditLogs(strconv.Itoa(item.AuditID))
	if err != nil {
		return model.AuditLog{}, fmt.Errorf("ERROR CreateAuditLogs | fetch err: %w", err)
	}

	fmt.Printf("INFO CreateAuditLogs | created audit_log: %+v\n", created)

	return created, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add UpdateByIdAuditLogs method to update AuditLog by audit_id
func (r *AuditLogsRepository) UpdateByIdAuditLogs(id string, item model.AuditLog) (model.AuditLog, error) {
	if strings.TrimSpace(item.UpdatedAt) == "" {
		item.UpdatedAt = time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	}
	item.UpdatedBy = coalesceActor(item.UpdatedBy)

	query := `UPDATE audit_logs
	SET table_name = $1,
		record_id = $2,
		action_id = $3,
		action_reason = $4,
		old_values = $5,
		new_values = $6,
		changed_columns = $7,
		updated_at = $8,
		updated_by = $9,
		olap_synced = $10
	WHERE audit_id = $11`

	result, err := r.db.Exec(
		query,
		item.TableName,
		item.RecordID,
		item.ActionID,
		item.ActionReason,
		item.OldValues,
		item.NewValues,
		item.ChangedColumns,
		item.UpdatedAt,
		item.UpdatedBy,
		item.OlapSynced,
		id,
	)
	if err != nil {
		return model.AuditLog{}, fmt.Errorf("ERROR UpdateByIdAuditLogs | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.AuditLog{}, fmt.Errorf("ERROR UpdateByIdAuditLogs | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.AuditLog{}, fmt.Errorf("ERROR UpdateByIdAuditLogs | id: %q | err: %w", id, sql.ErrNoRows)
	}

	updatedItem, err := r.ViewByIdAuditLogs(id)
	if err != nil {
		return model.AuditLog{}, fmt.Errorf("ERROR UpdateByIdAuditLogs | id: %q | fetch err: %w", id, err)
	}

	fmt.Printf("INFO UpdateByIdAuditLogs | id: %q | updated audit_log: %+v\n", id, updatedItem)

	return updatedItem, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add DeleteByIdAuditLogs method to delete AuditLog by audit_id
func (r *AuditLogsRepository) DeleteByIdAuditLogs(id string) (model.AuditLog, error) {
	existing, err := r.ViewByIdAuditLogs(id)
	if err != nil {
		return model.AuditLog{}, fmt.Errorf("ERROR DeleteByIdAuditLogs | id: %q | err: %w", id, err)
	}

	result, err := r.db.Exec(`DELETE FROM audit_logs WHERE audit_id = $1`, id)
	if err != nil {
		return model.AuditLog{}, fmt.Errorf("ERROR DeleteByIdAuditLogs | id: %q | err: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.AuditLog{}, fmt.Errorf("ERROR DeleteByIdAuditLogs | id: %q | rowsAffected err: %w", id, err)
	}
	if rowsAffected == 0 {
		return model.AuditLog{}, fmt.Errorf("ERROR DeleteByIdAuditLogs | id: %q | err: %w", id, sql.ErrNoRows)
	}

	fmt.Printf("INFO DeleteByIdAuditLogs | id: %q | deleted audit_log: %+v\n", id, existing)

	return existing, nil
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Add AmendByIdAuditLogs method to amend AuditLog by audit_id
func (r *AuditLogsRepository) AmendByIdAuditLogs(id string, item model.AuditLog) (model.AuditLog, error) {
	return r.UpdateByIdAuditLogs(id, item)
}
