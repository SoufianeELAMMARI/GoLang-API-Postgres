package handlers

import (
	"database/sql"
	"encoding/json"
	"golanghello/internal/service"
	"golanghello/pkg/response"
	"log"
	"net/http"
)

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(service *service.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

func (h *TaskHandler) HandleTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetTasks(w, r)
	case http.MethodPost:
		h.CreateTask(w, r)
	default:
		response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.service.GetAllTasks(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch tasks")
		log.Printf("Error fetching tasks: %v", err)
		return
	}
	response.JSON(w, http.StatusOK, tasks)
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	task, err := h.service.CreateTask(r.Context(), req.Title)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID        int    `json:"id"`
		Title     string `json:"title"`
		Completed bool   `json:"completed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	err := h.service.UpdateTask(r.Context(), req.ID, req.Title, req.Completed)
	if err == sql.ErrNoRows {
		response.Error(w, http.StatusNotFound, "Task not found")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update task")
		log.Printf("Error updating task: %v", err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "Task updated"})
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID int `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	err := h.service.DeleteTask(r.Context(), req.ID)
	if err == sql.ErrNoRows {
		response.Error(w, http.StatusNotFound, "Task not found")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete task")
		log.Printf("Error deleting task: %v", err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "Task deleted"})
}
