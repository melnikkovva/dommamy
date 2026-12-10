package ipr

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrValidation = errors.New("проверьте заполненные поля")
	ErrNotFound   = errors.New("элемент ИПР не найден")
	ErrNoMother   = errors.New("подопечная не найдена")
)

type Task struct {
	ID          int        `json:"id"`
	BlockID     int        `json:"block_id"`
	Title       string     `json:"title"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	Completed   bool       `json:"completed"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Block struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Goal      string    `json:"goal"`
	CreatedAt time.Time `json:"created_at"`
	Tasks     []Task    `json:"tasks"`
}

type Note struct {
	ID        int       `json:"id"`
	BlockID   *int      `json:"block_id,omitempty"`
	Text      string    `json:"text"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
}

type Overview struct {
	Blocks []Block `json:"blocks"`
	Notes  []Note  `json:"notes"`
}

type TaskInput struct {
	Title   string
	DueDate *time.Time
}

type CreateBlockInput struct {
	Title string
	Goal  string
	Tasks []TaskInput
}

type Repository interface {
	List(ctx context.Context, motherID int) (Overview, error)
	CreateBlock(ctx context.Context, motherID int, input CreateBlockInput) (Block, error)
	UpdateBlock(ctx context.Context, motherID, blockID int, title, goal string) (Block, error)
	AddTask(ctx context.Context, motherID, blockID int, task TaskInput) (Task, error)
	SetTaskCompleted(ctx context.Context, motherID, taskID int, completed bool) (Task, error)
	AddNote(ctx context.Context, motherID, userID int, blockID *int, text string) (Note, error)
}

type MotherDirectory interface {
	Exists(ctx context.Context, id int) (bool, error)
}

type Service struct {
	repo    Repository
	mothers MotherDirectory
}

func NewService(repo Repository, mothers MotherDirectory) *Service {
	return &Service{repo: repo, mothers: mothers}
}

func (s *Service) List(ctx context.Context, motherID int) (Overview, error) {
	if err := s.ensureMother(ctx, motherID); err != nil {
		return Overview{}, err
	}
	return s.repo.List(ctx, motherID)
}

func (s *Service) CreateBlock(ctx context.Context, motherID int, input CreateBlockInput) (Block, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Goal = strings.TrimSpace(input.Goal)
	if input.Title == "" || utf8.RuneCountInString(input.Title) > 200 || utf8.RuneCountInString(input.Goal) > 2000 || len(input.Tasks) == 0 || len(input.Tasks) > 50 {
		return Block{}, ErrValidation
	}
	for i := range input.Tasks {
		input.Tasks[i].Title = strings.TrimSpace(input.Tasks[i].Title)
		if input.Tasks[i].Title == "" || utf8.RuneCountInString(input.Tasks[i].Title) > 300 {
			return Block{}, ErrValidation
		}
	}
	if err := s.ensureMother(ctx, motherID); err != nil {
		return Block{}, err
	}
	return s.repo.CreateBlock(ctx, motherID, input)
}

func (s *Service) UpdateBlock(ctx context.Context, motherID, blockID int, title, goal string) (Block, error) {
	title, goal = strings.TrimSpace(title), strings.TrimSpace(goal)
	if title == "" || utf8.RuneCountInString(title) > 200 || utf8.RuneCountInString(goal) > 2000 {
		return Block{}, ErrValidation
	}
	if err := s.ensureMother(ctx, motherID); err != nil {
		return Block{}, err
	}
	return s.repo.UpdateBlock(ctx, motherID, blockID, title, goal)
}

func (s *Service) AddTask(ctx context.Context, motherID, blockID int, task TaskInput) (Task, error) {
	task.Title = strings.TrimSpace(task.Title)
	if task.Title == "" || utf8.RuneCountInString(task.Title) > 300 {
		return Task{}, ErrValidation
	}
	if err := s.ensureMother(ctx, motherID); err != nil {
		return Task{}, err
	}
	return s.repo.AddTask(ctx, motherID, blockID, task)
}

func (s *Service) SetTaskCompleted(ctx context.Context, motherID, taskID int, completed bool) (Task, error) {
	if err := s.ensureMother(ctx, motherID); err != nil {
		return Task{}, err
	}
	return s.repo.SetTaskCompleted(ctx, motherID, taskID, completed)
}

func (s *Service) AddNote(ctx context.Context, motherID, userID int, blockID *int, text string) (Note, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > 5000 || (blockID != nil && *blockID < 1) {
		return Note{}, ErrValidation
	}
	if err := s.ensureMother(ctx, motherID); err != nil {
		return Note{}, err
	}
	return s.repo.AddNote(ctx, motherID, userID, blockID, text)
}

func (s *Service) ensureMother(ctx context.Context, motherID int) error {
	exists, err := s.mothers.Exists(ctx, motherID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrNoMother
	}
	return nil
}
