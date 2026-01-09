package repository

import (
	"context"

	"todo_api/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateTodo(
	pool *pgxpool.Pool,
	title string,
	completed bool,
) (*models.Todo, error) {

	ctx := context.Background()

	const query = `
		INSERT INTO todos (title, completed)
		VALUES ($1, $2)
		RETURNING id, title, completed, created_at, updated_at
	`

	var todo models.Todo

	err := pool.QueryRow(ctx, query, title, completed).
		Scan(
			&todo.ID,
			&todo.Title,
			&todo.Completed,
			&todo.CreatedAt,
			&todo.UpdatedAt,
		)

	if err != nil {
		return nil, err
	}

	return &todo, nil
}


