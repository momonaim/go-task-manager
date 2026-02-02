package store

import (
	"errors"
	"go_task_manager/internal/models"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	ErrTaskNotFound = errors.New("task not found")
)

type TaskStore struct {
	mu    sync.RWMutex
	tasks map[string]models.Task
}

func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks: make(map[string]models.Task),
	}
}

func (s *TaskStore) Create(task models.Task) models.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	task.ID = uuid.New().String()
	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()

	s.tasks[task.ID] = task
	return task
}

func (s *TaskStore) GetAll() []models.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]models.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

func (s *TaskStore) GetByID(id string) (models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		return models.Task{}, ErrTaskNotFound
	}
	return task, nil
}

func (s *TaskStore) Update(id string, updatedTask models.Task) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]
	if !exists {
		return models.Task{}, ErrTaskNotFound
	}

	updatedTask.ID = id
	updatedTask.CreatedAt = task.CreatedAt
	updatedTask.UpdatedAt = time.Now()

	s.tasks[id] = updatedTask
	return updatedTask, nil
}

func (s *TaskStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return ErrTaskNotFound
	}

	delete(s.tasks, id)
	return nil
}
