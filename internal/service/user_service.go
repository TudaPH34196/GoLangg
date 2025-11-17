package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang-api/internal/middleware"
	"golang-api/internal/models"
	"golang-api/internal/permission"
	"golang-api/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// ValidatePassword kiểm tra mật khẩu hợp lệ
func (s *UserService) ValidatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("mật khẩu phải tối thiểu 8 ký tự")
	}

	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*(),.?":{}|<>]`).MatchString(password)

	if !hasUpper || !hasLower || !hasNumber || !hasSpecial {
		return errors.New("mật khẩu phải chứa chữ hoa, chữ thường, số và ký tự đặc biệt")
	}

	return nil
}

// ValidateEmail kiểm tra email hợp lệ
func (s *UserService) ValidateEmail(email string) error {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return errors.New("email không hợp lệ")
	}
	return nil
}

// ValidatePhone kiểm tra số điện thoại hợp lệ
func (s *UserService) ValidatePhone(phone string) error {
	// Loại bỏ khoảng trắng và ký tự đặc biệt
	phone = strings.TrimSpace(phone)

	// Kiểm tra định dạng Việt Nam
	phoneRegex := regexp.MustCompile(`^(\+84|0)[0-9]{9}$`)
	if !phoneRegex.MatchString(phone) {
		return errors.New("số điện thoại không hợp lệ (định dạng: 0123456789 hoặc +84123456789)")
	}

	return nil
}

// Register đăng ký người dùng mới
func (s *UserService) Register(email, phone, password, fullName string) (*models.User, error) {
	// Validate inputs
	if err := s.ValidateEmail(email); err != nil {
		return nil, err
	}

	if err := s.ValidatePhone(phone); err != nil {
		return nil, err
	}

	if err := s.ValidatePassword(password); err != nil {
		return nil, err
	}

	// Kiểm tra trùng email
	if s.repo.EmailExists(email) {
		return nil, errors.New("email đã được sử dụng")
	}

	// Kiểm tra trùng số điện thoại
	if s.repo.PhoneExists(phone) {
		return nil, errors.New("số điện thoại đã được sử dụng")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("lỗi mã hóa mật khẩu")
	}

	// Tạo user mới (quyền default = 0, không phải super admin)
	user := &models.User{
		Email:       email,
		PhoneNumber: phone,
		FullName:    fullName,
		Permissions: permission.PermissionReadProfile | permission.PermissionEditProfile | permission.PermissionUploadAvatar,
		IsSuperAdmin: false,
	}

	err = s.repo.CreateUser(user, string(hashedPassword))
	if err != nil {
		if strings.Contains(err.Error(), "Violation of UNIQUE KEY constraint") {
			if strings.Contains(err.Error(), "email") {
				return nil, errors.New("email đã được sử dụng")
			}
			if strings.Contains(err.Error(), "phone") {
				return nil, errors.New("số điện thoại đã được sử dụng")
			}
		}
		return nil, err
	}

	return user, nil
}

// Login đăng nhập
func (s *UserService) Login(emailOrPhone, password string) (*models.LoginResponse, error) {
	// DEBUG: In ra input
	fmt.Printf("[DEBUG] Login attempt - emailOrPhone: %s, password: %s\n", emailOrPhone, password)

	// Lấy password hash
	userID, passwordHash, err := s.repo.GetPasswordHash(emailOrPhone)
	if err != nil {
		fmt.Printf("[DEBUG] GetPasswordHash error: %v\n", err)
		return nil, fmt.Errorf("không tìm thấy user: %v", err)
	}
	
	fmt.Printf("[DEBUG] Found userID: %d\n", userID)
	fmt.Printf("[DEBUG] Stored hash: %s\n", passwordHash)

	// Kiểm tra password
	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))
	if err != nil {
		fmt.Printf("[DEBUG] Password compare error: %v\n", err)
		fmt.Printf("[DEBUG] Expected hash to match password: %s\n", password)
		return nil, fmt.Errorf("mật khẩu không đúng: %v", err)
	}
	
	fmt.Printf("[DEBUG] Password matched!\n")

	// Lấy thông tin user
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	// Tạo token
	token, err := middleware.GenerateToken(user.ID, user.Email, user.IsSuperAdmin, user.Permissions)
	if err != nil {
		return nil, errors.New("lỗi tạo token")
	}

	return &models.LoginResponse{
		Token:        token,
		UserID:       user.ID,
		Email:        user.Email,
		FullName:     user.FullName,
		AvatarURL:    user.AvatarURL.String,
		Permissions:  user.Permissions,
		IsSuperAdmin: user.IsSuperAdmin,
	}, nil
}

// GetUserInfo lấy thông tin người dùng
func (s *UserService) GetUserInfo(userID int) (*models.User, error) {
	return s.repo.GetUserByID(userID)
}

// UpdateUserProfile cập nhật thông tin người dùng
func (s *UserService) UpdateUserProfile(userID int, fullName string) error {
	return s.repo.UpdateProfile(userID, fullName, "")
}

// SaveAvatar lưu file avatar
func (s *UserService) SaveAvatar(userID int, fileContent []byte, filename string) (string, error) {
	// Tạo thư mục nếu chưa tồn tại
	uploadDir := "uploads/avatars"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		return "", err
	}

	// Tạo tên file duy nhất
	ext := filepath.Ext(filename)
	newFilename := strconv.Itoa(userID) + "_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ext
	filepath := filepath.Join(uploadDir, newFilename)

	// Lưu file
	if err := os.WriteFile(filepath, fileContent, 0644); err != nil {
		return "", err
	}

	return filepath, nil
}

// UpdateAvatar cập nhật avatar
func (s *UserService) UpdateAvatar(userID int, avatarPath string) error {
	return s.repo.UpdateProfile(userID, "", avatarPath)
}

// HasPermission kiểm tra quyền
func (s *UserService) HasPermission(userPermissions int64, requiredPermission int64) bool {
	return permission.HasPermission(userPermissions, requiredPermission)
}

// IsSuperAdmin kiểm tra là super admin
func (s *UserService) IsSuperAdmin(userID int) (bool, error) {
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return false, err
	}
	return user.IsSuperAdmin, nil
}
