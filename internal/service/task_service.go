package service

import (
	"context"
	"fmt"
	"golanghello/internal/models"
	"golanghello/internal/repository"
)

type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) GetAllTasks(ctx context.Context) ([]models.Task, error) {
	return s.repo.GetAll(ctx)
}

func (s *TaskService) CreateTask(ctx context.Context, title string) (*models.Task, error) {
	if title == "" {
		return nil, fmt.Errorf("title cannot be empty")
	}
	task := &models.Task{
		Title:     title,
		Completed: false,
	}
	err := s.repo.Create(ctx, task)
	return task, err
}

func (s *TaskService) UpdateTask(ctx context.Context, id int, title string, completed bool) error {
	task := &models.Task{
		ID:        id,
		Title:     title,
		Completed: completed,
	}
	return s.repo.Update(ctx, task)
}

func (s *TaskService) DeleteTask(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
