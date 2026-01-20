package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type Service struct {
	db *pgx.Conn
}

func NewService(dbURL string) (*Service, error) {
	conn, err := pgx.Connect(context.Background(), dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	_, err = conn.Exec(context.Background(), `
		CREATE TABLE IF NOT EXISTS numbers (
			id SERIAL PRIMARY KEY,
			value INTEGER NOT NULL
		); `)
	if err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	return &Service{db: conn}, nil
}

func (s *Service) AddNumber(ctx context.Context, num int) error {
	_, err := s.db.Exec(ctx, "INSERT INTO numbers (value) VALUES ($1)", num)
	return err
}

func (s *Service) GetSorted(ctx context.Context) ([]int, error) {
	rows, err := s.db.Query(ctx, "SELECT value FROM numbers ORDER BY value ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var numbers []int
	for rows.Next() {
		var num int
		err := rows.Scan(&num)
		if err != nil {
			return nil, err
		}
		numbers = append(numbers, num)
	}
	return numbers, err
}

func (s *Service) Close() error {
	return s.db.Close(context.Background())
}

func main() {
	r := gin.Default()

	dbURL := os.Getenv("dbURL")
	if dbURL == "" {
		dbURL = "postgres://postgres:password@postgres/numbers_test?sslmode=disable"
	}

	service, err := NewService(dbURL)
	if err != nil {
		log.Fatal("Failed to initialize service:", err)
	}
	defer func() {
		if err := service.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()

	r.POST("/add", func(c *gin.Context) {
		numStr := c.Query("number")
		if numStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "number parameter is required"})
			return
		}

		num, err := strconv.Atoi(numStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid number format"})
			return
		}

		err = service.AddNumber(c.Request.Context(), num)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save number"})
			return
		}

		sortedNumbers, err := service.GetSorted(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve sorted numbers"})
			return
		}

		c.JSON(http.StatusOK, sortedNumbers)
	})

	r.GET("/numbers", func(c *gin.Context) {
		sortedNumbers, err := service.GetSorted(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve numbers"})
			return
		}
		c.JSON(http.StatusOK, sortedNumbers)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = ":8080"
	}
	r.Run(port)
}
