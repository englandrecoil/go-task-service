package store

import (
	"sync"
	"testing"

	"github.com/englandrecoil/go-ecom-tech/internal/models"
)

func TestCreateTask(t *testing.T) {
	store := Store{
		tasks:  make(map[int]models.Task),
		mu:     sync.RWMutex{},
		nextID: 0,
	}

	tests := map[string]struct {
		task       models.CreateOrUpdateTaskReqParams
		expectedID int
	}{
		"correct_created_task": {
			task: models.CreateOrUpdateTaskReqParams{
				Title:       "Task1",
				Description: "Description2",
				IsDone:      false,
			},
			expectedID: 0,
		},
		"correct_next_id_increment": {
			task: models.CreateOrUpdateTaskReqParams{
				Title:       "Task2",
				Description: "Description3",
				IsDone:      false,
			},
			expectedID: 1,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			task, err := store.Create(tc.task)
			if err != nil {
				t.Fatalf("%s: expected no error, got: %v", name, err)
			}
			if task.ID != tc.expectedID {
				t.Fatalf("%s: expected id for created task equals to: %d, got: %d", name, tc.expectedID, task.ID)
			}
			if task.Title != tc.task.Title || task.Description != tc.task.Description || task.IsDone != tc.task.IsDone {
				t.Fatalf("%s: expected to be created task: %v, got: %v", name, tc.task, task)
			}
		})
	}
}

func TestCreateTaskConcurrently(t *testing.T) {
	store := Store{
		tasks:  make(map[int]models.Task),
		mu:     sync.RWMutex{},
		nextID: 0,
	}

	errCh := make(chan error, 2)
	wg := sync.WaitGroup{}
	wg.Add(2)

	go func() {
		_, err := store.Create(models.CreateOrUpdateTaskReqParams{
			Title:       "Task1",
			Description: "Description1",
			IsDone:      false,
		})
		errCh <- err
		wg.Done()
	}()

	go func() {
		_, err := store.Create(models.CreateOrUpdateTaskReqParams{
			Title:       "Task2",
			Description: "Description2",
			IsDone:      false,
		})
		errCh <- err
		wg.Done()
	}()

	wg.Wait()
	close(errCh)

	for err := range errCh {
		if err != nil {
			t.Fatalf("create_task_concurrently: expected no error, got: %v", err)
		}
	}
	if len(store.tasks) != 2 {
		t.Fatalf("create_task_concurrently: expected len(store.tasks) equals to: 2, got: %v", len(store.tasks))
	}
}

func TestDeleteTask(t *testing.T) {
	store := Store{
		tasks:  make(map[int]models.Task),
		mu:     sync.RWMutex{},
		nextID: 0,
	}

	tests := map[string]struct {
		id      int
		wantErr bool
	}{
		"successful_task_delete":   {id: 0, wantErr: false},
		"unsuccessful_task_delete": {id: 99, wantErr: true},
	}

	if _, err := store.Create(models.CreateOrUpdateTaskReqParams{
		Title:       "Task1",
		Description: "Description1",
		IsDone:      false,
	}); err != nil {
		t.Fatalf("delete_task: expected no error, got: %v", err)
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			err := store.Delete(tc.id)
			if tc.wantErr == false && err != nil {
				t.Fatalf("%s: expected no error, got: %v", name, err)
			}
			if tc.wantErr == true && err == nil {
				t.Fatalf("%s: expected error, got none", name)
			}
		})
	}
}

func TestGetTask(t *testing.T) {
	store := Store{
		tasks:  make(map[int]models.Task),
		mu:     sync.RWMutex{},
		nextID: 0,
	}

	tests := map[string]struct {
		id           int
		expectedTask models.Task
		exists       bool
	}{
		"task_exists": {
			id: 0,
			expectedTask: models.Task{
				Title:       "Task1",
				Description: "Description1",
				IsDone:      false,
			},
			exists: true,
		},
		"task_doesnt_exist": {id: 99, expectedTask: models.Task{}, exists: false},
	}

	if _, err := store.Create(models.CreateOrUpdateTaskReqParams{
		Title:       "Task1",
		Description: "Description1",
		IsDone:      false,
	}); err != nil {
		t.Fatalf("get_task: expected no error, got: %v", err)
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			task, exists := store.Get(tc.id)
			if exists != tc.exists {
				t.Fatalf("%s: expected task existence to be: %v, got: %v", name, tc.exists, exists)
			}
			if task != tc.expectedTask {
				t.Fatalf("%s: expected task to be equal to: %v, got: %v", name, tc.expectedTask, task)
			}
		})
	}

}

// TODO: add tests for Update()
func TestUpdateTask(t *testing.T) {

}
