package repository

import (
	"context"

	"todo_api/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
		RETURNING id, title, completed, created_at, updated_at, deleted_at
	`

	var todo models.Todo

	err := pool.QueryRow(ctx, query, title, completed).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
		&todo.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &todo, nil
}

// READ ALL
func GetAllTodos(pool *pgxpool.Pool) ([]models.Todo, error) {
	ctx := context.Background()

	const query = `
		SELECT id, title, completed, created_at, updated_at, deleted_at
		FROM todos
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	todos := make([]models.Todo, 0)

	for rows.Next() {
		var todo models.Todo

		if err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Completed,
			&todo.CreatedAt,
			&todo.UpdatedAt,
			&todo.DeletedAt,
		); err != nil {
			return nil, err
		}

		todos = append(todos, todo)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return todos, nil
}

// READ BY ID
func GetTodoById(
	pool *pgxpool.Pool,
	id uuid.UUID,
) (*models.Todo, error) {

	ctx := context.Background()

	const query = `
		SELECT id, title, completed, created_at, updated_at, deleted_at
		FROM todos
		WHERE id = $1 AND deleted_at IS NULL
	`

	var todo models.Todo

	err := pool.QueryRow(ctx, query, id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
		&todo.DeletedAt,
	)

	if err != nil {
		return nil, err 
	}

	return &todo, nil
}

func PatchTodo(
	pool *pgxpool.Pool,
	id uuid.UUID,
	input models.PatchTodoInput,
) (*models.Todo, error) {

	ctx := context.Background()

	const query = `
		UPDATE todos SET
			title = COALESCE($2, title),
			completed = COALESCE($3, completed),
			updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, title, completed, created_at, updated_at, deleted_at
	`

	var todo models.Todo

	err := pool.QueryRow(
		ctx,
		query,
		id,
		input.Title,
		input.Completed,
	).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
		&todo.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &todo, nil
}

// SOFT DELETE
func DeleteTodo(
	pool *pgxpool.Pool,
	id uuid.UUID,
) error {

	ctx := context.Background()

	const query = `
		UPDATE todos
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	cmdTag, err := pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
