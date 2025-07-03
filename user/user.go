package user

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type handler struct {
	db *sql.DB
}

func NewHandler(db *sql.DB) *handler {
	return &handler{db: db}
}

func (handler *handler) SaveUser(c *gin.Context) {
	var user User

	if err := c.Bind(&user); err != nil {
		return
	}

	stmt, err := db.Prepare("INSERT INTO users (name,email) values (?,?)")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}
	defer stmt.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	result, err := stmt.ExecContext(ctx, user.Name, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		slog.Warn(err.Error())
	}
	c.JSON(http.StatusOK, gin.H{
		"id": id,
	})
}

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
