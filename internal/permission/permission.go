package permission

const (
	PermissionReadProfile   int64 = 1 << iota // 1 - Xem thông tin cá nhân
	PermissionEditProfile                      // 2 - Sửa thông tin cá nhân
	PermissionUploadAvatar                     // 4 - Upload ảnh đại diện
	PermissionViewUsers                        // 8 - Xem danh sách người dùng
	PermissionEditUsers                        // 16 - Sửa thông tin người dùng khác
	PermissionDeleteUsers                      // 32 - Xóa người dùng
	PermissionManagePermissions                // 64 - Quản lý phân quyền
	PermissionViewLogs                         // 128 - Xem nhật ký hoạt động
	PermissionExportData                       // 256 - Xuất dữ liệu
)

func HasPermission(userPermissions int64, requiredPermission int64) bool {
	return (userPermissions & requiredPermission) != 0
}

func AddPermission(userPermissions int64, permissionToAdd int64) int64 {
	return userPermissions | permissionToAdd
}

func RemovePermission(userPermissions int64, permissionToRemove int64) int64 {
	return userPermissions & ^permissionToRemove
}

func TogglePermission(userPermissions int64, permission int64) int64 {
	return userPermissions ^ permission
}

func GetPermissionName(permission int64) string {
	permissionNames := map[int64]string{
		PermissionReadProfile:      "Xem thông tin cá nhân",
		PermissionEditProfile:      "Sửa thông tin cá nhân",
		PermissionUploadAvatar:     "Upload ảnh đại diện",
		PermissionViewUsers:        "Xem danh sách người dùng",
		PermissionEditUsers:        "Sửa thông tin người dùng khác",
		PermissionDeleteUsers:      "Xóa người dùng",
		PermissionManagePermissions: "Quản lý phân quyền",
		PermissionViewLogs:         "Xem nhật ký hoạt động",
		PermissionExportData:       "Xuất dữ liệu",
	}
	return permissionNames[permission]
}

func GetAllPermissions() []Permission {
	return []Permission{
		{PermissionReadProfile, "Xem thông tin cá nhân"},
		{PermissionEditProfile, "Sửa thông tin cá nhân"},
		{PermissionUploadAvatar, "Upload ảnh đại diện"},
		{PermissionViewUsers, "Xem danh sách người dùng"},
		{PermissionEditUsers, "Sửa thông tin người dùng khác"},
		{PermissionDeleteUsers, "Xóa người dùng"},
		{PermissionManagePermissions, "Quản lý phân quyền"},
		{PermissionViewLogs, "Xem nhật ký hoạt động"},
		{PermissionExportData, "Xuất dữ liệu"},
	}
}

type Permission struct {
	Value int64
	Name  string
}
