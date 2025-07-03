package main

import (
	"api/user"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "./users.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := gin.Default()

	userHandler := user.NewHandler(db)
	r.POST("/users", userHandler.SaveUser)

	srv := http.Server{
		Handler: r,
		Addr:    ":" + os.Getenv("PORT"),
	}

	sig, cancelHook := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancelHook()

	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-sig.Done()
	fmt.Println("shutting down...")

	ctxDown, cancelDown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelDown()
	if err := srv.Shutdown(ctxDown); err != nil {
		log.Fatal(err)
	}
	fmt.Println("bye")
}
