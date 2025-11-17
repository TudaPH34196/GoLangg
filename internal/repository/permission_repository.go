package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"golang-api/internal/models"
)

type PermissionRepository struct {
	db *sql.DB
}

func NewPermissionRepository(db *sql.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

// GetUserPermissions lấy quyền của user
func (r *PermissionRepository) GetUserPermissions(userID int) (int64, bool, error) {
	query := `
		SELECT permissions, is_super_admin 
		FROM users 
		WHERE id = @id
	`

	var permissions int64
	var isSuperAdmin bool

	err := r.db.QueryRow(query, sql.Named("id", userID)).Scan(&permissions, &isSuperAdmin)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, false, errors.New("người dùng không tồn tại")
		}
		return 0, false, err
	}

	return permissions, isSuperAdmin, nil
}

// SetUserPermissions set quyền cho user (chỉ super admin mới có thể)
func (r *PermissionRepository) SetUserPermissions(adminID, targetUserID int, newPermissions int64) error {
	// Kiểm tra admin có phải super admin không
	_, isAdmin, err := r.GetUserPermissions(adminID)
	if err != nil {
		return err
	}

	if !isAdmin {
		return errors.New("chỉ super admin mới có thể thay đổi quyền")
	}

	// Không cho super admin tự thay đổi quyền của chính mình
	if adminID == targetUserID {
		return errors.New("không thể thay đổi quyền của chính mình")
	}

	query := `
		UPDATE users 
		SET permissions = @permissions, updated_at = GETDATE()
		WHERE id = @id
	`

	_, err = r.db.Exec(query,
		sql.Named("id", targetUserID),
		sql.Named("permissions", newPermissions),
	)

	if err != nil {
		fmt.Printf("[DEBUG] SetUserPermissions error: %v\n", err)
		return err
	}

	fmt.Printf("[DEBUG] SetUserPermissions - Admin: %d set permissions %d for user %d\n", adminID, newPermissions, targetUserID)
	return nil
}

// AddPermissionToUser thêm quyền cho user
func (r *PermissionRepository) AddPermissionToUser(adminID, targetUserID int, permission int64) error {
	// Kiểm tra admin
	_, isAdmin, err := r.GetUserPermissions(adminID)
	if err != nil {
		return err
	}

	if !isAdmin {
		return errors.New("chỉ super admin mới có thể thay đổi quyền")
	}

	query := `
		UPDATE users 
		SET permissions = permissions | @permission, updated_at = GETDATE()
		WHERE id = @id
	`

	_, err = r.db.Exec(query,
		sql.Named("id", targetUserID),
		sql.Named("permission", permission),
	)

	return err
}

// RemovePermissionFromUser loại bỏ quyền từ user
func (r *PermissionRepository) RemovePermissionFromUser(adminID, targetUserID int, permission int64) error {
	// Kiểm tra admin
	_, isAdmin, err := r.GetUserPermissions(adminID)
	if err != nil {
		return err
	}

	if !isAdmin {
		return errors.New("chỉ super admin mới có thể thay đổi quyền")
	}

	query := `
		UPDATE users 
		SET permissions = permissions & ~@permission, updated_at = GETDATE()
		WHERE id = @id
	`

	_, err = r.db.Exec(query,
		sql.Named("id", targetUserID),
		sql.Named("permission", permission),
	)

	return err
}

// GetAllUsersPermissions lấy quyền của tất cả user (chỉ super admin)
func (r *PermissionRepository) GetAllUsersPermissions(adminID int) ([]models.UserPermissionInfo, error) {
	// Kiểm tra admin
	_, isAdmin, err := r.GetUserPermissions(adminID)
	if err != nil {
		return nil, err
	}

	if !isAdmin {
		return nil, errors.New("chỉ super admin mới có quyền xem danh sách phân quyền")
	}

	query := `
		SELECT id, email, full_name, permissions, is_super_admin 
		FROM users 
		ORDER BY is_super_admin DESC, id ASC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.UserPermissionInfo

	for rows.Next() {
		var userPerm models.UserPermissionInfo
		err := rows.Scan(
			&userPerm.ID,
			&userPerm.Email,
			&userPerm.FullName,
			&userPerm.Permissions,
			&userPerm.IsSuperAdmin,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, userPerm)
	}

	return result, rows.Err()
}
