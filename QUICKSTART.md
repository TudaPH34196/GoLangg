# ⚡ Quick Start Guide (Hướng Dẫn Nhanh)

## 🎯 5 Bước Để Chạy Ứng Dụng

### Bước 1: Chuẩn Bị SQL Server
```sql
-- Mở SSMS, chạy lệnh này:
CREATE DATABASE GolangDB;
```

### Bước 2: Cấu Hình .env
```env
DB_SERVER=localhost\SQLEXPRESS
DB_USER=sa
DB_PASSWORD=YourPassword
DB_NAME=GolangDB
```

### Bước 3: Chạy SQL Script
- Mở `db/init.sql` trong SSMS
- Thực thi toàn bộ script
- ✅ Các bảng và dữ liệu sẽ được tạo

### Bước 4: Tải Dependencies
```bash
cd d:\Freelance\GoLang
go mod download
go mod tidy
```

### Bước 5: Chạy Server
```bash
go run main.go
```

✅ Truy cập: http://localhost:8080

---

## 👤 Tài Khoản Admin

```
Email: admin@example.com
Mật khẩu: Admin@12345
Quyền: Super Admin
```

---

## 📝 Danh Sách Tính Năng

### ✅ Hoàn Thành
- [x] Đăng ký (kiểm tra trùng email/phone, mã hóa password)
- [x] Đăng nhập (email/phone + password)
- [x] Quản lý phân quyền (bitwise operations)
- [x] Xem/sửa thông tin user
- [x] Upload ảnh avatar
- [x] JWT authentication
- [x] Frontend hoàn chỉnh
- [x] SQL Server schema

---

## 🔗 Các Trang Chính

| URL | Mô Tả |
|-----|-------|
| `http://localhost:8080/` | Trang chính |
| `http://localhost:8080/register` | Đăng ký |
| `http://localhost:8080/login` | Đăng nhập |
| `http://localhost:8080/profile` | Trang cá nhân |

---

## 📚 API Reference

### Đăng Ký
```
POST /api/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "phone_number": "0123456789",
  "password": "Pass@12345",
  "full_name": "User Name"
}

Response:
{
  "message": "Đăng ký thành công",
  "data": {
    "id": 2,
    "email": "user@example.com",
    "phone_number": "0123456789",
    "full_name": "User Name"
  }
}
```

### Đăng Nhập
```
POST /api/auth/login
Content-Type: application/json

{
  "email_or_phone": "user@example.com",
  "password": "Pass@12345"
}

Response:
{
  "message": "Đăng nhập thành công",
  "data": {
    "token": "eyJhbGc...",
    "user_id": 2,
    "email": "user@example.com",
    "full_name": "User Name",
    "is_super_admin": false
  }
}
```

### Lấy Thông Tin Profile
```
GET /api/user/profile
Authorization: Bearer {token}

Response:
{
  "message": "Lấy thông tin thành công",
  "data": {
    "id": 2,
    "email": "user@example.com",
    "phone_number": "0123456789",
    "full_name": "User Name",
    "avatar_url": "uploads/avatars/2_123456789.jpg",
    "permissions": 7,
    "is_super_admin": false,
    "created_at": "2025-11-17T...",
    "updated_at": "2025-11-17T..."
  }
}
```

### Cập Nhật Profile
```
PUT /api/user/profile
Authorization: Bearer {token}
Content-Type: application/json

{
  "full_name": "New Name"
}
```

### Upload Avatar
```
POST /api/user/avatar
Authorization: Bearer {token}
Content-Type: multipart/form-data

[File: avatar]
```

### Lấy Danh Sách Quyền
```
GET /api/user/permissions
Authorization: Bearer {token}

Response:
{
  "message": "Lấy quyền thành công",
  "data": {
    "is_super_admin": false,
    "permissions": [
      {
        "value": 1,
        "name": "Xem thông tin cá nhân"
      },
      {
        "value": 2,
        "name": "Sửa thông tin cá nhân"
      },
      {
        "value": 4,
        "name": "Upload ảnh đại diện"
      }
    ]
  }
}
```

---

## 🔐 Yêu Cầu Mật Khẩu

- Tối thiểu 8 ký tự
- Chứa chữ hoa (A-Z)
- Chứa chữ thường (a-z)
- Chứa số (0-9)
- Chứa ký tự đặc biệt (!@#$%^&*)

**Ví dụ hợp lệ:** `Pass@12345`

---

## 📂 Cấu Trúc Thư Mục

```
d:\Freelance\GoLang\
├── main.go              ← API Server
├── go.mod
├── go.sum
├── app.exe              ← Build executable
├── .env                 ← Configuration
├── static/              ← Frontend
│   ├── index.html
│   ├── register.html
│   ├── login.html
│   ├── profile.html
│   ├── styles.css
│   └── app.js
├── db/
│   └── init.sql         ← Database schema
├── internal/
│   ├── models/
│   ├── middleware/
│   ├── permission/
│   ├── repository/
│   └── service/
└── uploads/
    └── avatars/         ← User avatars
```

---

## 🚀 Chạy Server (3 Cách)

### Cách 1: Go Run
```bash
go run main.go
```

### Cách 2: Build & Run
```bash
go build -o app.exe .
.\app.exe
```

### Cách 3: Build & Deploy
```bash
# Windows
go build -o app.exe .
# Copy app.exe, static/, uploads/ đến server
```

---

## ❌ Troubleshooting

| Lỗi | Giải Pháp |
|-----|----------|
| "Không kết nối DB" | Kiểm tra .env, SQL Server đang chạy? |
| "Port 8080 đã sử dụng" | `netstat -ano \| findstr :8080` để tìm PID rồi kill |
| "Invalid token" | Đăng nhập lại |
| "File upload lỗi" | Kiểm tra thư mục `uploads/avatars/` có quyền ghi |

---

## 📞 Liên Hệ Hỗ Trợ

Nếu gặp vấn đề:
1. Xem logs trong terminal
2. Mở DevTools (F12) → Console xem lỗi
3. Kiểm tra Network tab xem API response

---

**Chúc vui! 🎉**
