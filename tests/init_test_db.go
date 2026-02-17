package main

import (
	"context"
	"fmt"
	"gin-quickstart/initializers"
	"gin-quickstart/models"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitTestDB()(func(), error) {
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "postgres:latest",
		ExposedPorts:  []string{"5432/tcp"},
		Env:          map[string]string{"POSTGRES_PASSWORD": "postgres", "POSTGRES_USER": "postgres", "POSTGRES_DB": "user_service_test"},
		WaitingFor:   wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(60 * time.Second),
	}

	fmt.Println("Starting test database container..." + req.Image)
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, err
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, err
	}

	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		return nil, err
	}

	dsn := "host=%s port=%s user=postgres password=postgres dbname=user_service_test sslmode=disable"
	dsn = fmt.Sprintf(dsn, host, port.Port())

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	initializers.DB = db
	db.AutoMigrate(&models.User{}, &models.Post{})
	cleanup := func() {
		container.Terminate(ctx)
	}
	
	return cleanup, nil
}