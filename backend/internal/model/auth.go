package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Add soft-delete fields (DeletedAt, DeletedBy, IsDeleted) to AuthUser model
type AuthUser struct {
	UserID    int    `json:"user_id"`
	UserName  string `json:"user_name"`
	FullName  string `json:"full_name"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
	CreatedBy string `json:"created_by"`
	UpdatedAt string `json:"updated_at"`
	UpdatedBy string `json:"updated_by"`
	DeletedAt string `json:"deleted_at"`
	DeletedBy string `json:"deleted_by"`
	IsDeleted int    `json:"is_deleted"`
}
