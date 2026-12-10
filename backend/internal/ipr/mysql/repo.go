package mysql

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"backend/internal/ipr"
)

type Repo struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) List(ctx context.Context, motherID int) (ipr.Overview, error) {
	overview := ipr.Overview{Blocks: []ipr.Block{}, Notes: []ipr.Note{}}
	blockIndexes := make(map[int]int)
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, title, goal, created_at FROM ipr_block WHERE mother_id = ? ORDER BY created_at, id`, motherID)
	if err != nil {
		return overview, err
	}
	for rows.Next() {
		var block ipr.Block
		if err := rows.Scan(&block.ID, &block.Title, &block.Goal, &block.CreatedAt); err != nil {
			rows.Close()
			return overview, err
		}
		block.Tasks = []ipr.Task{}
		blockIndexes[block.ID] = len(overview.Blocks)
		overview.Blocks = append(overview.Blocks, block)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return overview, err
	}
	rows.Close()

	rows, err = r.db.QueryContext(ctx, `
		SELECT t.id, t.block_id, t.title, t.due_date, t.completed, t.completed_at, t.created_at
		FROM ipr_task t
		JOIN ipr_block b ON b.id = t.block_id
		WHERE b.mother_id = ?
		ORDER BY t.due_date IS NULL, t.due_date, t.created_at, t.id`, motherID)
	if err != nil {
		return overview, err
	}
	for rows.Next() {
		var task ipr.Task
		var dueDate, completedAt sql.NullTime
		if err := rows.Scan(&task.ID, &task.BlockID, &task.Title, &dueDate, &task.Completed, &completedAt, &task.CreatedAt); err != nil {
			rows.Close()
			return overview, err
		}
		if dueDate.Valid {
			task.DueDate = &dueDate.Time
		}
		if completedAt.Valid {
			task.CompletedAt = &completedAt.Time
		}
		if index, ok := blockIndexes[task.BlockID]; ok {
			overview.Blocks[index].Tasks = append(overview.Blocks[index].Tasks, task)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return overview, err
	}
	rows.Close()

	rows, err = r.db.QueryContext(ctx, `
		SELECT n.id, n.block_id, n.text,
			COALESCE(NULLIF(TRIM(CONCAT(u.first_name, ' ', u.last_name)), ''), 'Сотрудник'), n.created_at
		FROM ipr_note n
		LEFT JOIN app_user u ON u.id = n.author_id
		WHERE n.mother_id = ?
		ORDER BY n.created_at DESC, n.id DESC`, motherID)
	if err != nil {
		return overview, err
	}
	defer rows.Close()
	for rows.Next() {
		var note ipr.Note
		var blockID sql.NullInt64
		if err := rows.Scan(&note.ID, &blockID, &note.Text, &note.Author, &note.CreatedAt); err != nil {
			return overview, err
		}
		if blockID.Valid {
			id := int(blockID.Int64)
			note.BlockID = &id
		}
		overview.Notes = append(overview.Notes, note)
	}
	return overview, rows.Err()
}

func (r *Repo) CreateBlock(ctx context.Context, motherID int, input ipr.CreateBlockInput) (ipr.Block, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ipr.Block{}, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `INSERT INTO ipr_block (mother_id, title, goal) VALUES (?, ?, ?)`, motherID, input.Title, input.Goal)
	if err != nil {
		return ipr.Block{}, err
	}
	blockID, err := result.LastInsertId()
	if err != nil {
		return ipr.Block{}, err
	}
	block := ipr.Block{ID: int(blockID), Title: input.Title, Goal: input.Goal, CreatedAt: time.Now(), Tasks: make([]ipr.Task, 0, len(input.Tasks))}
	for _, task := range input.Tasks {
		dueDate := nullTime(task.DueDate)
		result, err := tx.ExecContext(ctx, `INSERT INTO ipr_task (block_id, title, due_date) VALUES (?, ?, ?)`, blockID, task.Title, dueDate)
		if err != nil {
			return ipr.Block{}, err
		}
		taskID, err := result.LastInsertId()
		if err != nil {
			return ipr.Block{}, err
		}
		block.Tasks = append(block.Tasks, ipr.Task{
			ID: int(taskID), BlockID: block.ID, Title: task.Title, DueDate: task.DueDate, CreatedAt: block.CreatedAt,
		})
	}
	if err := tx.Commit(); err != nil {
		return ipr.Block{}, err
	}
	return block, nil
}

func (r *Repo) UpdateBlock(ctx context.Context, motherID, blockID int, title, goal string) (ipr.Block, error) {
	result, err := r.db.ExecContext(ctx,
		`UPDATE ipr_block SET title = ?, goal = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND mother_id = ?`,
		title, goal, blockID, motherID)
	if err != nil {
		return ipr.Block{}, err
	}
	if affected, err := result.RowsAffected(); err != nil {
		return ipr.Block{}, err
	} else if affected == 0 {
		var exists int
		if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM ipr_block WHERE id = ? AND mother_id = ?`, blockID, motherID).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
			return ipr.Block{}, ipr.ErrNotFound
		} else if err != nil {
			return ipr.Block{}, err
		}
	}
	return r.getBlock(ctx, motherID, blockID)
}

func (r *Repo) AddTask(ctx context.Context, motherID, blockID int, task ipr.TaskInput) (ipr.Task, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO ipr_task (block_id, title, due_date)
		SELECT id, ?, ? FROM ipr_block WHERE id = ? AND mother_id = ?`,
		task.Title, nullTime(task.DueDate), blockID, motherID)
	if err != nil {
		return ipr.Task{}, err
	}
	if affected, err := result.RowsAffected(); err != nil {
		return ipr.Task{}, err
	} else if affected == 0 {
		return ipr.Task{}, ipr.ErrNotFound
	}
	taskID, err := result.LastInsertId()
	if err != nil {
		return ipr.Task{}, err
	}
	return r.getTask(ctx, motherID, int(taskID))
}

func (r *Repo) SetTaskCompleted(ctx context.Context, motherID, taskID int, completed bool) (ipr.Task, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE ipr_task t
		JOIN ipr_block b ON b.id = t.block_id
		SET t.completed = ?, t.completed_at = IF(?, COALESCE(t.completed_at, CURRENT_TIMESTAMP), NULL), t.updated_at = CURRENT_TIMESTAMP
		WHERE t.id = ? AND b.mother_id = ?`, completed, completed, taskID, motherID)
	if err != nil {
		return ipr.Task{}, err
	}
	if affected, err := result.RowsAffected(); err != nil {
		return ipr.Task{}, err
	} else if affected == 0 {
		return r.getTask(ctx, motherID, taskID)
	}
	return r.getTask(ctx, motherID, taskID)
}

func (r *Repo) AddNote(ctx context.Context, motherID, userID int, blockID *int, text string) (ipr.Note, error) {
	var result sql.Result
	var err error
	if blockID == nil {
		result, err = r.db.ExecContext(ctx, `INSERT INTO ipr_note (mother_id, author_id, text) VALUES (?, ?, ?)`, motherID, userID, text)
	} else {
		result, err = r.db.ExecContext(ctx, `
			INSERT INTO ipr_note (mother_id, block_id, author_id, text)
			SELECT ?, id, ?, ? FROM ipr_block WHERE id = ? AND mother_id = ?`, motherID, userID, text, *blockID, motherID)
	}
	if err != nil {
		return ipr.Note{}, err
	}
	if affected, err := result.RowsAffected(); err != nil {
		return ipr.Note{}, err
	} else if affected == 0 {
		return ipr.Note{}, ipr.ErrNotFound
	}
	noteID, err := result.LastInsertId()
	if err != nil {
		return ipr.Note{}, err
	}
	return r.getNote(ctx, motherID, int(noteID))
}

func (r *Repo) getBlock(ctx context.Context, motherID, blockID int) (ipr.Block, error) {
	var block ipr.Block
	err := r.db.QueryRowContext(ctx,
		`SELECT id, title, goal, created_at FROM ipr_block WHERE id = ? AND mother_id = ?`, blockID, motherID).
		Scan(&block.ID, &block.Title, &block.Goal, &block.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ipr.Block{}, ipr.ErrNotFound
	}
	if err != nil {
		return ipr.Block{}, err
	}
	block.Tasks = []ipr.Task{}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, block_id, title, due_date, completed, completed_at, created_at
		FROM ipr_task WHERE block_id = ? ORDER BY due_date IS NULL, due_date, created_at, id`, blockID)
	if err != nil {
		return ipr.Block{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var task ipr.Task
		var dueDate, completedAt sql.NullTime
		if err := rows.Scan(&task.ID, &task.BlockID, &task.Title, &dueDate, &task.Completed, &completedAt, &task.CreatedAt); err != nil {
			return ipr.Block{}, err
		}
		if dueDate.Valid {
			task.DueDate = &dueDate.Time
		}
		if completedAt.Valid {
			task.CompletedAt = &completedAt.Time
		}
		block.Tasks = append(block.Tasks, task)
	}
	return block, rows.Err()
}

func (r *Repo) getTask(ctx context.Context, motherID, taskID int) (ipr.Task, error) {
	var task ipr.Task
	var dueDate, completedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT t.id, t.block_id, t.title, t.due_date, t.completed, t.completed_at, t.created_at
		FROM ipr_task t JOIN ipr_block b ON b.id = t.block_id
		WHERE t.id = ? AND b.mother_id = ?`, taskID, motherID).
		Scan(&task.ID, &task.BlockID, &task.Title, &dueDate, &task.Completed, &completedAt, &task.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ipr.Task{}, ipr.ErrNotFound
	}
	if err != nil {
		return ipr.Task{}, err
	}
	if dueDate.Valid {
		task.DueDate = &dueDate.Time
	}
	if completedAt.Valid {
		task.CompletedAt = &completedAt.Time
	}
	return task, nil
}

func (r *Repo) getNote(ctx context.Context, motherID, noteID int) (ipr.Note, error) {
	var note ipr.Note
	var blockID sql.NullInt64
	err := r.db.QueryRowContext(ctx, `
		SELECT n.id, n.block_id, n.text,
			COALESCE(NULLIF(TRIM(CONCAT(u.first_name, ' ', u.last_name)), ''), 'Сотрудник'), n.created_at
		FROM ipr_note n LEFT JOIN app_user u ON u.id = n.author_id
		WHERE n.id = ? AND n.mother_id = ?`, noteID, motherID).
		Scan(&note.ID, &blockID, &note.Text, &note.Author, &note.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ipr.Note{}, ipr.ErrNotFound
	}
	if err != nil {
		return ipr.Note{}, err
	}
	if blockID.Valid {
		id := int(blockID.Int64)
		note.BlockID = &id
	}
	return note, nil
}

func nullTime(value *time.Time) sql.NullTime {
	if value == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *value, Valid: true}
}
