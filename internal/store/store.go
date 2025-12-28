package store

import (
	"sync"

	"github.com/englandrecoil/go-ecom-tech/internal/handlers"
	"github.com/englandrecoil/go-ecom-tech/internal/models"
)

type Store struct {
	tasks  map[int]models.Task
	mu     sync.RWMutex
	nextID int
}

func (s *Store) Create(task handlers.CreateTaskRequestParams) (models.Task, error) {
	newTask := models.Task{}

	s.mu.Lock()
	defer s.mu.Unlock()

	newTask.ID = s.nextID
	newTask.Title = task.Title
	newTask.Description = task.Description
	newTask.IsDone = task.IsDone
	s.tasks[newTask.ID] = newTask
	s.nextID++

	return newTask, nil
}
