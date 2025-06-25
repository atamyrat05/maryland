package main

import (
	"context"
	"fmt"
	handler "maryland/internal/delivery"
	"maryland/internal/repository"
	"maryland/internal/service"
	"maryland/pkg/database"
	"maryland/pkg/server"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func main() {
	logrus.SetFormatter(new(logrus.JSONFormatter))
	gin.SetMode(gin.ReleaseMode)

	if err := InitConfig(); err != nil {
		logrus.Fatalf("Can not read config file: %s", err.Error())
	}

	if err := godotenv.Load(); err != nil {
		logrus.Fatalf("Can not read env: %s", err.Error())
	}

	db, err := database.ConnectDB(database.Config{
		Host:     viper.GetString("db.host"),
		Port:     viper.GetString("db.port"),
		Username: viper.GetString("db.username"),
		DBName:   viper.GetString("db.dbname"),
		Sslmode:  viper.GetString("db.sslmode"),
		Password: viper.GetString("db.password"),
	})
	if err != nil {
		logrus.Fatalf("Can not connected to db: %s", err.Error())
	}

	defer func() {
		if err := db.Close(); err != nil {
			logrus.Errorf("DB connection close error: %s", err.Error())
		}
	}()

	repo := repository.NewRepository(db)
	service := service.NewService(repo)
	handler := handler.NewHandler(service)

	srv := new(server.Server)

	go func() {
		if err := srv.Run(viper.GetString("port"), handler.InitRoutes()); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Server not work: %s", err.Error())
		}
	}()

	fmt.Println("Server running at 8088 port...")
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logrus.Println("Server closing...")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logrus.Fatalf("Failed to closed server: %s", err.Error())
	}

	logrus.Println("Server succesfully closed")
}

func InitConfig() error {
	viper.AddConfigPath("configs")
	viper.SetConfigName("config")
	return viper.ReadInConfig()
}
