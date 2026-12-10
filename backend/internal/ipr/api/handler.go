package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"backend/internal/auth"
	"backend/internal/ipr"
	"backend/internal/shared/httpx"
)

type Service interface {
	List(ctx context.Context, motherID int) (ipr.Overview, error)
	CreateBlock(ctx context.Context, motherID int, input ipr.CreateBlockInput) (ipr.Block, error)
	UpdateBlock(ctx context.Context, motherID, blockID int, title, goal string) (ipr.Block, error)
	AddTask(ctx context.Context, motherID, blockID int, task ipr.TaskInput) (ipr.Task, error)
	SetTaskCompleted(ctx context.Context, motherID, taskID int, completed bool) (ipr.Task, error)
	AddNote(ctx context.Context, motherID, userID int, blockID *int, text string) (ipr.Note, error)
}

type Handler struct {
	service Service
	mapper  *httpx.ErrorMapper
}

func New(service Service) *Handler {
	return &Handler{
		service: service,
		mapper: httpx.NewErrorMapper(
			httpx.WithNotFound(ipr.ErrNotFound, ipr.ErrNoMother),
			httpx.WithValidation(ipr.ErrValidation),
		),
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/mother/{id}/ipr", h.list)
	mux.HandleFunc("POST /api/mother/{id}/ipr/blocks", h.createBlock)
	mux.HandleFunc("PUT /api/mother/{id}/ipr/blocks/{blockId}", h.updateBlock)
	mux.HandleFunc("POST /api/mother/{id}/ipr/blocks/{blockId}/tasks", h.addTask)
	mux.HandleFunc("PUT /api/mother/{id}/ipr/tasks/{taskId}", h.setTaskCompleted)
	mux.HandleFunc("POST /api/mother/{id}/ipr/notes", h.addNote)
}

type taskRequest struct {
	Title   string `json:"title"`
	DueDate string `json:"due_date"`
}

type createBlockRequest struct {
	Title string        `json:"title"`
	Goal  string        `json:"goal"`
	Tasks []taskRequest `json:"tasks"`
}

type updateBlockRequest struct {
	Title string `json:"title"`
	Goal  string `json:"goal"`
}

type taskStatusRequest struct {
	Completed bool `json:"completed"`
}

type noteRequest struct {
	BlockID *int   `json:"block_id"`
	Text    string `json:"text"`
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	motherID, ok := h.authorizedMother(w, r)
	if !ok {
		return
	}
	result, err := h.service.List(r.Context(), motherID)
	if err != nil {
		h.mapper.Handle(w, "list IPR", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) createBlock(w http.ResponseWriter, r *http.Request) {
	motherID, ok := h.authorizedMother(w, r)
	if !ok {
		return
	}
	req, ok := readJSON[createBlockRequest](w, r)
	if !ok {
		return
	}
	tasks := make([]ipr.TaskInput, 0, len(req.Tasks))
	for _, task := range req.Tasks {
		dueDate, err := parseDate(task.DueDate)
		if err != nil {
			httpx.WriteError(w, http.StatusUnprocessableEntity, "укажите корректный срок задачи")
			return
		}
		tasks = append(tasks, ipr.TaskInput{Title: task.Title, DueDate: dueDate})
	}
	block, err := h.service.CreateBlock(r.Context(), motherID, ipr.CreateBlockInput{Title: req.Title, Goal: req.Goal, Tasks: tasks})
	if err != nil {
		h.mapper.Handle(w, "create IPR block", err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, block)
}

func (h *Handler) updateBlock(w http.ResponseWriter, r *http.Request) {
	motherID, ok := h.authorizedMother(w, r)
	if !ok {
		return
	}
	blockID, ok := pathID(w, r, "blockId")
	if !ok {
		return
	}
	req, ok := readJSON[updateBlockRequest](w, r)
	if !ok {
		return
	}
	block, err := h.service.UpdateBlock(r.Context(), motherID, blockID, req.Title, req.Goal)
	if err != nil {
		h.mapper.Handle(w, "update IPR block", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, block)
}

func (h *Handler) addTask(w http.ResponseWriter, r *http.Request) {
	motherID, ok := h.authorizedMother(w, r)
	if !ok {
		return
	}
	blockID, ok := pathID(w, r, "blockId")
	if !ok {
		return
	}
	req, ok := readJSON[taskRequest](w, r)
	if !ok {
		return
	}
	dueDate, err := parseDate(req.DueDate)
	if err != nil {
		httpx.WriteError(w, http.StatusUnprocessableEntity, "укажите корректный срок задачи")
		return
	}
	task, err := h.service.AddTask(r.Context(), motherID, blockID, ipr.TaskInput{Title: req.Title, DueDate: dueDate})
	if err != nil {
		h.mapper.Handle(w, "add IPR task", err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, task)
}

func (h *Handler) setTaskCompleted(w http.ResponseWriter, r *http.Request) {
	motherID, ok := h.authorizedMother(w, r)
	if !ok {
		return
	}
	taskID, ok := pathID(w, r, "taskId")
	if !ok {
		return
	}
	req, ok := readJSON[taskStatusRequest](w, r)
	if !ok {
		return
	}
	task, err := h.service.SetTaskCompleted(r.Context(), motherID, taskID, req.Completed)
	if err != nil {
		h.mapper.Handle(w, "update IPR task", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, task)
}

func (h *Handler) addNote(w http.ResponseWriter, r *http.Request) {
	motherID, ok := h.authorizedMother(w, r)
	if !ok {
		return
	}
	req, ok := readJSON[noteRequest](w, r)
	if !ok {
		return
	}
	claims, err := auth.CurrentUser(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "необходима авторизация")
		return
	}
	note, err := h.service.AddNote(r.Context(), motherID, claims.UserID, req.BlockID, req.Text)
	if err != nil {
		h.mapper.Handle(w, "add IPR note", err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, note)
}

func (h *Handler) authorizedMother(w http.ResponseWriter, r *http.Request) (int, bool) {
	motherID, err := httpx.PathID(r, "id")
	if err != nil || motherID < 1 {
		httpx.WriteError(w, http.StatusBadRequest, "incorrect id")
		return 0, false
	}
	if !auth.RequireOwnershipOrAdmin(w, r, motherID) {
		return 0, false
	}
	return motherID, true
}

func pathID(w http.ResponseWriter, r *http.Request, name string) (int, bool) {
	id, err := httpx.PathID(r, name)
	if err != nil || id < 1 {
		httpx.WriteError(w, http.StatusBadRequest, "incorrect id")
		return 0, false
	}
	return id, true
}

func readJSON[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	value, err := httpx.ReadJSON[T](w, r)
	if err == nil {
		return value, true
	}
	if httpx.IsMaxBytesExceeded(err) {
		httpx.WriteError(w, http.StatusRequestEntityTooLarge, "request body too large")
	} else {
		httpx.WriteError(w, http.StatusBadRequest, "incorrect JSON")
	}
	return value, false
}

func parseDate(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	date, err := time.Parse(httpx.LocalDate, value)
	if err != nil {
		return nil, errors.New("incorrect date")
	}
	return &date, nil
}
