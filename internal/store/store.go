package store

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/englandrecoil/go-ecom-tech/internal/models"
)

type Store struct {
	tasks  map[int]models.Task
	mu     sync.RWMutex
	nextID int
}

func NewStore() *Store {
	return &Store{
		tasks:  make(map[int]models.Task),
		nextID: 0,
	}
}

func (s *Store) Create(ctx context.Context, task models.CreateOrUpdateTaskReqParams) (models.Task, error) {
	select {
	case <-ctx.Done():
		return models.Task{}, ctx.Err()
	default:
	}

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

func (s *Store) Delete(ctx context.Context, id int) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	s.mu.Lock()

	if _, ok := s.tasks[id]; !ok {
		return errors.New("task doesn't exist")
	}
	delete(s.tasks, id)

	s.mu.Unlock()
	return nil
}

func (s *Store) GetByID(ctx context.Context, id int) (data models.Task, exists bool, err error) {
	select {
	case <-ctx.Done():
		return models.Task{}, false, ctx.Err()
	default:
	}

	s.mu.RLock()

	task, ok := s.tasks[id]
	if !ok {
		return task, ok, nil
	}

	s.mu.RUnlock()
	return task, ok, nil
}

func (s *Store) GetAll(ctx context.Context) ([]models.Task, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]models.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (s *Store) Update(ctx context.Context, id int, task models.CreateOrUpdateTaskReqParams) (models.Task, error) {
	select {
	case <-ctx.Done():
		return models.Task{}, ctx.Err()
	default:
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	updatedTask := models.Task{}
	if _, ok := s.tasks[id]; !ok {
		return updatedTask, fmt.Errorf("task %d doesn't exist", id)
	}

	updatedTask.ID = id
	updatedTask.Title = task.Title
	updatedTask.Description = task.Description
	updatedTask.IsDone = task.IsDone

	s.tasks[id] = updatedTask

	return updatedTask, nil
}

func (s *Store) Patch(ctx context.Context, id int, task models.PatchTaskReqParams) (models.Task, error) {
	select {
	case <-ctx.Done():
		return models.Task{}, ctx.Err()
	default:
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	oldTask, ok := s.tasks[id]
	if !ok {
		return models.Task{}, fmt.Errorf("task %d doesn't exist", id)
	}

	if task.Title != nil {
		oldTask.Title = *task.Title
	}
	if task.Description != nil {
		oldTask.Description = *task.Description
	}
	if task.IsDone != nil {
		oldTask.IsDone = *task.IsDone
	}

	s.tasks[id] = oldTask

	return oldTask, nil
}
