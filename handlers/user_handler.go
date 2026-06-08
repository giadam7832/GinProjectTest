package handlers

import (
	"api/config"
	"api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ユーザー一覧取得
func GetUsers(c *gin.Context) {
	var users []models.User
	err := config.DB.Select(&users, "SELECT * FROM test_table")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}

// ユーザー登録
func CreateUser(c *gin.Context) {

	// リクエスト情報のバインド
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// DB書き込み
	_, err := config.DB.Exec(`
		INSERT INTO test_table (user_id, user_name)
		VALUES
			($1, $2)
	`, user.UserID, user.UserName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User created successfully"})
}
