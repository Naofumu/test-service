package main

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
)

func setupTestDB(t *testing.T) *pgx.Conn {
	conn, err := pgx.Connect(context.Background(), "postgres://postgres:password@postgres/numbers_test?sslmode=disable")
	assert.NoError(t, err)

	_, err = conn.Exec(context.Background(), "DELETE FROM numbers")
	assert.NoError(t, err)

	return conn
}

func TestNumberService(t *testing.T) {
	conn := setupTestDB(t)
	defer conn.Close(context.Background())

	service, err := NewService("postgres://postgres:password@postgres/numbers_test?sslmode=disable")
	assert.NoError(t, err)
	defer func() {
		if err := service.Close(); err != nil {
			fmt.Printf("Error closing service: %v\n", err)
		}
	}()

	t.Run("Add and retrieve numbers in sorted order", func(t *testing.T) {
		err := service.AddNumber(context.Background(), 3)
		assert.NoError(t, err)

		sortedNumbers, err := service.GetSorted(context.Background())
		assert.NoError(t, err)
		assert.Equal(t, []int{3}, sortedNumbers)
	})

	t.Run("Multiple additions maintain sort order", func(t *testing.T) {
		testCases := []struct {
			input    int
			expected []int
		}{
			{input: 2, expected: []int{2, 3}},
			{input: 7, expected: []int{2, 3, 7}},
			{input: 1, expected: []int{1, 2, 3, 7}},
		}

		for _, tc := range testCases {
			err := service.AddNumber(context.Background(), tc.input)
			assert.NoError(t, err)

			sortedNumbers, err := service.GetSorted(context.Background())
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, sortedNumbers)
		}
	})
}
