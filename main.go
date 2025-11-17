package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"golang-api/internal/middleware"
	"golang-api/internal/models"
	"golang-api/internal/permission"
	"golang-api/internal/repository"
	"golang-api/internal/service"

	_ "github.com/denisenkom/go-mssqldb"
)

var (
	db                 *sql.DB
	userService        *service.UserService
	permissionService  *service.PermissionService
)

func main() {
	// Load .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Không thể tải file .env")
	}

	// Kết nối database
	connString := fmt.Sprintf(
		"server=%s;user id=%s;password=%s;database=%s;encrypt=disable",
		os.Getenv("DB_SERVER"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err = sql.Open("sqlserver", connString)
	if err != nil {
		log.Fatal("Lỗi kết nối:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Không thể kết nối database:", err)
	}
	fmt.Println("✅ Kết nối database thành công!")

	// Initialize service
	userRepo := repository.NewUserRepository(db)
	userService = service.NewUserService(userRepo)
	
	permissionRepo := repository.NewPermissionRepository(db)
	permissionService = service.NewPermissionService(permissionRepo)

	// Setup Gin
	r := gin.Default()

	// Serve static files
	r.Static("/static", "./static")
	r.Static("/uploads", "./uploads")

	// HTML routes
	r.GET("/", func(c *gin.Context) {
		c.File("static/index.html")
	})
	r.GET("/register", func(c *gin.Context) {
		c.File("static/register.html")
	})
	r.GET("/login", func(c *gin.Context) {
		c.File("static/login.html")
	})
	r.GET("/profile", func(c *gin.Context) {
		c.File("static/profile.html")
	})
	r.GET("/admin/permissions", func(c *gin.Context) {
		c.File("static/permission-admin.html")
	})

	// Public APIs
	r.POST("/api/auth/register", registerHandler)
	r.POST("/api/auth/login", loginHandler)

	// Protected APIs
	protectedGroup := r.Group("/api")
	protectedGroup.Use(middleware.AuthMiddleware())
	{
		// User APIs
		protectedGroup.GET("/user/profile", getUserProfileHandler)
		protectedGroup.PUT("/user/profile", updateUserProfileHandler)
		protectedGroup.POST("/user/avatar", uploadAvatarHandler)
		protectedGroup.GET("/user/permissions", getUserPermissionsHandler)
		
		// Permission Management APIs (Admin only)
		protectedGroup.GET("/admin/permissions/list", getAllUsersPermissions)
		protectedGroup.GET("/admin/permissions/users", getAllUsersPermissions)
		protectedGroup.POST("/admin/permissions/set", setUserPermissions)
		protectedGroup.POST("/admin/permissions/add", addPermissionToUser)
		protectedGroup.POST("/admin/permissions/remove", removePermissionFromUser)
	}

	r.Run(":8080")
}

// registerHandler xử lý đăng ký
func registerHandler(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	user, err := userService.Register(req.Email, req.PhoneNumber, req.Password, req.FullName)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Đăng ký thành công",
		Data: gin.H{
			"id":           user.ID,
			"email":        user.Email,
			"phone_number": user.PhoneNumber,
			"full_name":    user.FullName,
		},
	})
}

// loginHandler xử lý đăng nhập
func loginHandler(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	loginResp, err := userService.Login(req.EmailOrPhone, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Đăng nhập thành công",
		Data:    loginResp,
	})
}

// getUserProfileHandler lấy thông tin profile
func getUserProfileHandler(c *gin.Context) {
	userID := middleware.GetUserID(c)

	// Chỉ cho phép user có quyền xem profile hoặc super admin
	canView, err := permissionService.CheckPermission(userID, permission.PermissionReadProfile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !canView {
		c.JSON(http.StatusForbidden, gin.H{"error": "Bạn không có quyền xem thông tin cá nhân"})
		return
	}

	user, err := userService.GetUserInfo(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Lấy thông tin thành công",
		Data:    user,
	})
}

// updateUserProfileHandler cập nhật thông tin profile
func updateUserProfileHandler(c *gin.Context) {
	userID := middleware.GetUserID(c)

	// Kiểm tra quyền PermissionEditProfile
	canEdit, err := permissionService.CheckPermission(userID, permission.PermissionEditProfile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !canEdit {
		c.JSON(http.StatusForbidden, gin.H{"error": "Bạn không có quyền chỉnh sửa thông tin cá nhân"})
		return
	}

	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	profileErr := userService.UpdateUserProfile(userID, req.FullName)
	if profileErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": profileErr.Error()})
		return
	}

	user, _ := userService.GetUserInfo(userID)
	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Cập nhật thành công",
		Data:    user,
	})
}

// uploadAvatarHandler upload avatar
func uploadAvatarHandler(c *gin.Context) {
	userID := middleware.GetUserID(c)

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File không hợp lệ"})
		return
	}

	files := form.File["avatar"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng chọn file"})
		return
	}

	fileHeader := files[0]
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi mở file"})
		return
	}
	defer file.Close()

	// Đọc file content
	fileContent, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi đọc file"})
		return
	}

	// Lưu file
	filePath, err := userService.SaveAvatar(userID, fileContent, fileHeader.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi lưu file"})
		return
	}

	// Cập nhật trong database
	err = userService.UpdateAvatar(userID, filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi cập nhật avatar"})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Upload avatar thành công",
		Data:    gin.H{"avatar_url": filePath},
	})
}

// getUserPermissionsHandler lấy danh sách quyền của user
func getUserPermissionsHandler(c *gin.Context) {
	userID := middleware.GetUserID(c)
	userPermissions := middleware.GetPermissions(c)

	user, err := userService.GetUserInfo(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// Danh sách quyền của user
	userPerms := []gin.H{}
	allPerms := permission.GetAllPermissions()

	for _, p := range allPerms {
		if userService.HasPermission(userPermissions, p.Value) {
			userPerms = append(userPerms, gin.H{
				"value": p.Value,
				"name":  p.Name,
			})
		}
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Lấy quyền thành công",
		Data: gin.H{
			"is_super_admin": user.IsSuperAdmin,
			"permissions":    userPerms,
		},
	})
}

// ===== PERMISSION MANAGEMENT APIs (Admin Only) =====

// getPermissionsList lấy danh sách tất cả quyền
func getPermissionsList(c *gin.Context) {
	userID := middleware.GetUserID(c)

	// Chỉ super admin mới xem được
	canAccess, err := permissionService.CheckPermission(userID, 0) // Super admin check
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !canAccess {
		c.JSON(http.StatusForbidden, gin.H{"error": "Chỉ super admin mới có quyền này"})
		return
	}

	perms := permissionService.GetPermissionsList()
	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Danh sách quyền",
		Data:    perms,
	})
}

// getAllUsersPermissions lấy danh sách phân quyền của tất cả user
func getAllUsersPermissions(c *gin.Context) {
	userID := middleware.GetUserID(c)

	result, err := permissionService.GetAllUsersPermissions(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Danh sách phân quyền",
		Data:    result,
	})
}

// setUserPermissions set quyền cho user
func setUserPermissions(c *gin.Context) {
	adminID := middleware.GetUserID(c)

	var req models.SetPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	err := permissionService.SetUserPermissions(adminID, int(req.TargetUserID), req.Permissions)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Cập nhật quyền thành công",
	})
}

// addPermissionToUser thêm quyền cho user
func addPermissionToUser(c *gin.Context) {
	adminID := middleware.GetUserID(c)

	var req models.AddPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	err := permissionService.AddPermission(adminID, int(req.TargetUserID), req.Permission)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Thêm quyền thành công",
	})
}

// removePermissionFromUser loại bỏ quyền từ user
func removePermissionFromUser(c *gin.Context) {
	adminID := middleware.GetUserID(c)

	var req models.RemovePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	err := permissionService.RemovePermission(adminID, int(req.TargetUserID), req.Permission)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Loại bỏ quyền thành công",
	})
}
