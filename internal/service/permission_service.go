package service

import (
	"errors"
	"fmt"

	"golang-api/internal/permission"
	"golang-api/internal/repository"
)

type PermissionService struct {
	repo *repository.PermissionRepository
}

func NewPermissionService(repo *repository.PermissionRepository) *PermissionService {
	return &PermissionService{repo: repo}
}

// CheckPermission kiểm tra user có quyền cụ thể hay không
// Super admin luôn có toàn quyền
func (s *PermissionService) CheckPermission(userID int, requiredPermission int64) (bool, error) {
	userPerms, isSuperAdmin, err := s.repo.GetUserPermissions(userID)
	if err != nil {
		return false, err
	}

	// Super admin có toàn quyền
	if isSuperAdmin {
		fmt.Printf("[DEBUG] User %d is super admin - ALLOWED\n", userID)
		return true, nil
	}

	// Kiểm tra quyền bitwise
	hasPermission := permission.HasPermission(userPerms, requiredPermission)
	fmt.Printf("[DEBUG] User %d permission check - Required: %d, Has: %v\n", userID, requiredPermission, hasPermission)

	return hasPermission, nil
}

// SetUserPermissions set quyền cho user (chỉ super admin)
func (s *PermissionService) SetUserPermissions(adminID, targetUserID int, newPermissions int64) error {
	if adminID == targetUserID {
		return errors.New("không thể thay đổi quyền của chính mình")
	}

	fmt.Printf("[DEBUG] SetUserPermissions - Admin: %d setting permissions %d for user %d\n", adminID, newPermissions, targetUserID)
	return s.repo.SetUserPermissions(adminID, targetUserID, newPermissions)
}

// AddPermission thêm quyền cho user
func (s *PermissionService) AddPermission(adminID, targetUserID int, permissionValue int64) error {
	permName := permission.GetPermissionName(permissionValue)
	fmt.Printf("[DEBUG] Adding permission '%s' (%d) to user %d by admin %d\n", permName, permissionValue, targetUserID, adminID)
	return s.repo.AddPermissionToUser(adminID, targetUserID, permissionValue)
}

// RemovePermission loại bỏ quyền từ user
func (s *PermissionService) RemovePermission(adminID, targetUserID int, permissionValue int64) error {
	permName := permission.GetPermissionName(permissionValue)
	fmt.Printf("[DEBUG] Removing permission '%s' (%d) from user %d by admin %d\n", permName, permissionValue, targetUserID, adminID)
	return s.repo.RemovePermissionFromUser(adminID, targetUserID, permissionValue)
}

// GetAllUsersPermissions lấy danh sách phân quyền
func (s *PermissionService) GetAllUsersPermissions(adminID int) (interface{}, error) {
	users, err := s.repo.GetAllUsersPermissions(adminID)
	if err != nil {
		return nil, err
	}

	// Format output
	var result []map[string]interface{}
	for _, user := range users {
		userPerms := map[string]interface{}{
			"id":             user.ID,
			"email":          user.Email,
			"full_name":      user.FullName,
			"permissions":    user.Permissions,
			"is_super_admin": user.IsSuperAdmin,
			"permission_list": []map[string]interface{}{},
		}

		// Danh sách quyền chi tiết
		if !user.IsSuperAdmin {
			allPerms := permission.GetAllPermissions()
			for _, p := range allPerms {
				if permission.HasPermission(user.Permissions, p.Value) {
					userPerms["permission_list"] = append(userPerms["permission_list"].([]map[string]interface{}), map[string]interface{}{
						"value": p.Value,
						"name":  p.Name,
					})
				}
			}
		} else {
			userPerms["permission_list"] = "Super Admin (Toàn quyền)"
		}

		result = append(result, userPerms)
	}

	return result, nil
}

// GetPermissionsList lấy danh sách tất cả quyền
func (s *PermissionService) GetPermissionsList() []permission.Permission {
	return permission.GetAllPermissions()
}
