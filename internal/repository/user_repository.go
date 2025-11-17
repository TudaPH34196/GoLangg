package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"golang-api/internal/models"
	"strings"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateUser tạo người dùng mới
func (r *UserRepository) CreateUser(user *models.User, hashedPassword string) error {
	query := `
		INSERT INTO users (email, phone_number, password, full_name, permissions, is_super_admin, created_at, updated_at)
		VALUES (@email, @phone, @password, @full_name, @permissions, @is_super_admin, GETDATE(), GETDATE())
		SELECT CAST(SCOPE_IDENTITY() as int)
	`

	var id int
	err := r.db.QueryRow(query,
		sql.Named("email", user.Email),
		sql.Named("phone", user.PhoneNumber),
		sql.Named("password", hashedPassword),
		sql.Named("full_name", user.FullName),
		sql.Named("permissions", user.Permissions),
		sql.Named("is_super_admin", user.IsSuperAdmin),
	).Scan(&id)

	if err != nil {
		return err
	}
	user.ID = id
	return nil
}

// GetUserByEmail lấy người dùng theo email
func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	query := `
		SELECT id, email, phone_number, password, full_name, avatar_url, permissions, is_super_admin, created_at, updated_at
		FROM users WHERE email = @email
	`

	user := &models.User{}
	var password string

	err := r.db.QueryRow(query, sql.Named("email", email)).Scan(
		&user.ID,
		&user.Email,
		&user.PhoneNumber,
		&password,
		&user.FullName,
		&user.AvatarURL,
		&user.Permissions,
		&user.IsSuperAdmin,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("người dùng không tồn tại")
		}
		return nil, err
	}

	return user, nil
}

// GetUserByPhone lấy người dùng theo số điện thoại
func (r *UserRepository) GetUserByPhone(phone string) (*models.User, error) {
	query := `
		SELECT id, email, phone_number, password, full_name, avatar_url, permissions, is_super_admin, created_at, updated_at
		FROM users WHERE phone_number = @phone
	`

	user := &models.User{}
	var password string

	err := r.db.QueryRow(query, sql.Named("phone", phone)).Scan(
		&user.ID,
		&user.Email,
		&user.PhoneNumber,
		&password,
		&user.FullName,
		&user.AvatarURL,
		&user.Permissions,
		&user.IsSuperAdmin,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("người dùng không tồn tại")
		}
		return nil, err
	}

	return user, nil
}

// GetUserByID lấy người dùng theo ID
func (r *UserRepository) GetUserByID(id int) (*models.User, error) {
	query := `
		SELECT id, email, phone_number, full_name, avatar_url, permissions, is_super_admin, created_at, updated_at
		FROM users WHERE id = @id
	`

	user := &models.User{}
	err := r.db.QueryRow(query, sql.Named("id", id)).Scan(
		&user.ID,
		&user.Email,
		&user.PhoneNumber,
		&user.FullName,
		&user.AvatarURL,
		&user.Permissions,
		&user.IsSuperAdmin,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("người dùng không tồn tại")
		}
		return nil, err
	}

	return user, nil
}

// GetPasswordHash lấy password hash của người dùng
func (r *UserRepository) GetPasswordHash(emailOrPhone string) (int, string, error) {
	query := `
		SELECT id, password FROM users 
		WHERE email = @param OR phone_number = @param
	`

	var id int
	var password string
	err := r.db.QueryRow(query, sql.Named("param", emailOrPhone)).Scan(&id, &password)

	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Printf("[DEBUG Repository] User not found with: %s\n", emailOrPhone)
			return 0, "", errors.New("người dùng không tồn tại")
		}
		fmt.Printf("[DEBUG Repository] Database error: %v\n", err)
		return 0, "", err
	}

	fmt.Printf("[DEBUG Repository] Found user - ID: %d, Password hash length: %d\n", id, len(password))
	fmt.Printf("[DEBUG Repository] Password hash: %s\n", password)
	
	return id, password, nil
}

// UpdateProfile cập nhật thông tin người dùng
// fullName hoặc avatarURL truyền vào chuỗi rỗng sẽ được hiểu là "không cập nhật trường đó"
func (r *UserRepository) UpdateProfile(userID int, fullName, avatarURL string) error {
	// Xây dựng câu lệnh động để tránh ghi đè full_name thành chuỗi rỗng
	setClauses := []string{}
	args := []any{sql.Named("id", userID)}

	if fullName != "" {
		setClauses = append(setClauses, "full_name = @full_name")
		args = append(args, sql.Named("full_name", fullName))
	}

	if avatarURL != "" {
		setClauses = append(setClauses, "avatar_url = @avatar_url")
		args = append(args, sql.Named("avatar_url", avatarURL))
	}

	// Nếu không có trường nào cần cập nhật thì bỏ qua
	if len(setClauses) == 0 {
		return nil
	}

	// Luôn cập nhật updated_at
	setClause := strings.Join(setClauses, ", ") + ", updated_at = GETDATE()"

	query := fmt.Sprintf(`
		UPDATE users
		SET %s
		WHERE id = @id
	`, setClause)

	_, err := r.db.Exec(query, args...)
	return err
}

// EmailExists kiểm tra email đã tồn tại chưa
func (r *UserRepository) EmailExists(email string) bool {
	query := "SELECT COUNT(1) FROM users WHERE email = @email"
	var count int
	r.db.QueryRow(query, sql.Named("email", email)).Scan(&count)
	return count > 0
}

// PhoneExists kiểm tra số điện thoại đã tồn tại chưa
func (r *UserRepository) PhoneExists(phone string) bool {
	query := "SELECT COUNT(1) FROM users WHERE phone_number = @phone"
	var count int
	r.db.QueryRow(query, sql.Named("phone", phone)).Scan(&count)
	return count > 0
}
