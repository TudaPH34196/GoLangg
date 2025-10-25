package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/gin-gonic/gin"
)

var db *sql.DB

type RegisterResponse struct {
	Message  string `json:"message"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Message  string `json:"message"`
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func main() {
	connString := "server=localhost;user id=sa;password=Dinhanhtu2004;database=GolangDB;encrypt=disable"
	var err error
	db, err = sql.Open("sqlserver", connString)
	if err != nil {
		log.Fatal("Lỗi kết nối:", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("Không thể kết nối database:", err)
	}
	fmt.Println("✅ Kết nối database thành công!")

	r := gin.Default()
	r.POST("/register", register)
	r.POST("/login", login)
	log.Fatal(r.Run(":8080"))
}

func register(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	_, err := db.Exec("INSERT INTO users(username, password) VALUES(@p1, @p2)", username, password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể thêm người dùng"})
		return
	}

	c.JSON(http.StatusOK, RegisterResponse{
		Message:  "Đăng ký thành công",
		Username: username,
		Password: password,
	})
}

func login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	row := db.QueryRow("SELECT id FROM users WHERE username=@p1 AND password=@p2", username, password)
	var id int
	if err := row.Scan(&id); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sai tài khoản hoặc mật khẩu"})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		Message:  "Đăng nhập thành công",
		UserID:   id,
		Username: username,
		Password: password,
	})
}
