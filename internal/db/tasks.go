package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Task method's

// CreateTask
func (s *Store) CreateTask(ctx context.Context, t Task) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO scheduler (date, title, comment, repeat)
			VALUES (?, ?, ?, ?)`,
		t.Date, t.Title, t.Comment, t.Repeat,
	)
	if err != nil {
		return 0, fmt.Errorf("create task: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("last insert id: %w", err)
	}
	s.logger.Info("task created", "id", id, "title", t.Title)
	return id, nil
}

// GetTask
func (s *Store) GetTask(ctx context.Context, id int64) (Task, error) {
	var t Task
	err := s.db.QueryRowContext(ctx,
		`SELECT id, date, title, comment, repeat
		FROM scheduler WHERE id = ?`, id,
	).Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return Task{}, fmt.Errorf("task %d not found", id)
		}
		return Task{}, fmt.Errorf("get task: %w", err)
	}
	return t, nil
}

// ListTasks
func (s *Store) ListTasks(ctx context.Context, search string) ([]Task, error) {
	query := `SELECT id, date, title, comment, repeat FROM scheduler`
	args := []any{}
	where := []string{}

	if search != "" {
		where = append(where, "(title LIKE ? OR comment LIKE ?)")
		args = append(args, "%"+search+"%", "%"+search+"%")
	}
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY date, id"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}

	defer rows.Close()

	tasks := make([]Task, 0)
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, fmt.Errorf("list tasks: %w", err)
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// UpdateTask
func (s *Store) UpdateTask(ctx context.Context, t Task) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE scheduler Set date = ?, title = ?, comment = ?, repeat = ?
		WHERE id = ?`,
		t.Date, t.Title, t.Comment, t.Repeat, t.ID,
	)
	if err != nil {
		return fmt.Errorf("update task: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("task %d not found", t.ID)
	}

	return nil
}

// DeleteTask
func (s *Store) DeleteTask(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	return nil
}
