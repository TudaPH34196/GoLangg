-- Tạo bảng users
CREATE TABLE users (
    id INT PRIMARY KEY IDENTITY(1,1),
    email NVARCHAR(255) UNIQUE NOT NULL,
    phone_number NVARCHAR(15) UNIQUE NOT NULL,
    password NVARCHAR(MAX) NOT NULL,
    full_name NVARCHAR(255),
    avatar_url NVARCHAR(MAX),
    permissions BIGINT DEFAULT 0,
    is_super_admin BIT DEFAULT 0,
    created_at DATETIME DEFAULT GETDATE(),
    updated_at DATETIME DEFAULT GETDATE()
);

-- Insert tài khoản admin
-- Password: 123456 được mã hóa bằng bcrypt
-- Hash được tạo từ password "123456" với bcrypt cost=10
INSERT INTO users (email, phone_number, password, full_name, permissions, is_super_admin, created_at, updated_at)
VALUES (
    'admin@example.com',
    '0123456789',
    '$2a$10$epI35v1XXJnPRZQhGMIX8uMSu9FhnbyDBQ0ty/riQVGOYonHaGcJe',
    'Administrator',
    0,
    1,
    GETDATE(),
    GETDATE()
);

-- Tạo bảng log (tùy chọn để track hoạt động)
CREATE TABLE audit_logs (
    id INT PRIMARY KEY IDENTITY(1,1),
    user_id INT NOT NULL FOREIGN KEY REFERENCES users(id),
    action NVARCHAR(255),
    details NVARCHAR(MAX),
    created_at DATETIME DEFAULT GETDATE()
);
