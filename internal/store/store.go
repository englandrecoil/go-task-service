package store

import (
	"errors"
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

	newTask.ID = s.nextID
	newTask.Title = task.Title
	newTask.Description = task.Description
	newTask.IsDone = task.IsDone

	s.tasks[newTask.ID] = newTask
	s.nextID++

	s.mu.Unlock()
	return newTask, nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()

	if _, ok := s.tasks[id]; !ok {
		return errors.New("item doesn't exist")
	}
	delete(s.tasks, id)

	s.mu.Unlock()
	return nil
}

func (s *Store) Get(id int) (models.Task, error) {
	s.mu.RLock()

	task, ok := s.tasks[id]
	if !ok {
		return models.Task{}, errors.New("task doesn't exists")
	}

	s.mu.RUnlock()
	return task, nil
}
