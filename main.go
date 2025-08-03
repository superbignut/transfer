package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"net/http"
	"time"
)

type User struct {
	UserID    string `gorm:"primaryKey" json:"userId"`
	Phone     string `gorm:"column:phone;unique;not null" json:"mobilePhoneNum"`
	Password  string `gorm:"column:password;not null" json:"password"`
	UserName  string `gorm:"column:username" json:"userName"`
	CreatedAt int64  `gorm:"column:created_time"`
	UpdatedAt int64  `gorm:"column:updated_time"`
}

// table name define.
func (u *User) TableName() string {
	return "users"
}

var db *gorm.DB

func initDB() {

	/*
		dsn := "host=localhost user=gorm password=gorm dbname=gorm port=9920 sslmode=disable TimeZone=Asia/Shanghai"
		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	*/
	dsn := "host=localhost user=bignut password=123 dbname=mkdb port=5432 sslmode=disable TimeZone=Asia/Shanghai"
	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database\n")
	}
	// 自动迁移
	db.AutoMigrate(&User{})
}

func listTables(db *gorm.DB) error {
	tables, err := db.Migrator().GetTables()
	if err != nil {
		return err
	}
	fmt.Println("Tables in database:")
	for _, table := range tables {
		fmt.Println("-", table)
	}

	// 获取表的列信息
	columns, err := db.Migrator().ColumnTypes(&User{}) // 替换为你的模b型
	if err != nil {
		return fmt.Errorf("failed to get columns for table %s: %w", tables, err)
	}

	// 打印列信息
	for _, column := range columns {
		nullable, _ := column.Nullable() // 忽略错误
		fmt.Printf("  - Column: %-20s Type: %-15s Nullable: %v\n",
			column.Name(),
			column.DatabaseTypeName(),
			nullable,
		)
	}

	return nil
}

func main() {

	nums := []int{10, 20, 30, 40}

	for i, num := range nums {
		fmt.Println("Index:", i, num)
	}

	return

	initDB()
	xiaoming := User{UserID: "A1", Phone: "123", Password: "Product A", UserName: "10", CreatedAt: 123, UpdatedAt: 456}
	result := db.Create(&xiaoming) // 通过数据的指针来创建
	fmt.Println(result)

	fmt.Println("\n")

	listTables(db)

}

func main1() {
	initDB()

	r := gin.Default()

	r.POST("/user/register", register)
	r.POST("/user/login", login)

	r.Run(":8080")
}

type RegisterRequest struct {
	Phone    string `json:"mobilePhoneNum" binding:"required,numeric,len=11"`
	Password string `json:"password" binding:"required,min=6,max=11"`
	UserName string `json:"userName"`
}

type LoginRequest struct {
	Phone    string `json:"mobilePhoneNum" binding:"required,numeric,len=11"`
	Password string `json:"password" binding:"required,min=6,max=11"`
}

type Response struct {
	ErrorCode int         `json:"errorCode"`
	Result    interface{} `json:"result"`
}

func register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{ErrorCode: -20001, Result: nil})
		return
	}

	user := User{
		UserID:   generateUserID(), // 自定义函数生成用户ID
		Phone:    req.Phone,
		Password: req.Password, // 在实际应用中，应对密码进行加密存储
		UserName: req.UserName,
	}

	if result := db.Create(&user); result.Error != nil {
		c.JSON(http.StatusInternalServerError, Response{ErrorCode: -10000, Result: nil})
		return
	}

	c.JSON(http.StatusOK, Response{ErrorCode: 0, Result: gin.H{"userId": user.UserID, "userName": user.UserName}})
}

func login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{ErrorCode: -20001, Result: nil})
		return
	}

	var user User
	if result := db.Where("phone = ? AND password = ?", req.Phone, req.Password).First(&user); result.Error != nil {
		c.JSON(http.StatusUnauthorized, Response{ErrorCode: -20004, Result: nil})
		return
	}

	c.JSON(http.StatusOK, Response{ErrorCode: 0, Result: gin.H{"token": "generated_token"}}) // 实际应用中生成并返回一个token
}

func generateUserID() string {
	// 简单生成一个用户ID，实际应用中可能需要更复杂的逻辑
	return time.Now().Format("20060102150405") + "000001"
}
