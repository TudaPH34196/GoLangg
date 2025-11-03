package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	_ "github.com/denisenkom/go-mssqldb"
)

var db *sql.DB

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Không thể tải file .env")
	}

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

	r := gin.Default()
	r.POST("/register", register)
	r.POST("/login", login)

	r.Run(":8080")
}

func validatePassword(pw string) bool {
	if len(pw) < 8 {
		return false
	}
	re := regexp.MustCompile(`[!@#~$%^&*(),.?":{}|<>]`)
	return re.MatchString(pw)
}

func register(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	if !validatePassword(password) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mật khẩu phải >=8 ký tự và chứa ký tự đặc biệt"})
		return
	}

	// 🔐 Mã hoá mật khẩu trước khi lưu
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể mã hoá mật khẩu"})
		return
	}

	_, err = db.Exec("INSERT INTO users (username, password) VALUES (@username, @password)",
		sql.Named("username", username),
		sql.Named("password", string(hashedPassword)))

	if err != nil {
		log.Println("Lỗi thêm người dùng:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể thêm người dùng"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Đăng ký thành công",
		"username": username,
	})
}

func login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	row := db.QueryRow("SELECT id, password FROM users WHERE username=@p1", username)
	var id int
	var hashedPassword string
	err := row.Scan(&id, &hashedPassword)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sai tài khoản hoặc mật khẩu"})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sai tài khoản hoặc mật khẩu"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Đăng nhập thành công",
		"user_id":  id,
		"username": username,
	})
}
