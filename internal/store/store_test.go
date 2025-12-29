package store

import (
	"fmt"
	"sync"
	"testing"

	"github.com/englandrecoil/go-ecom-tech/internal/models"
)

func newTestStore() *Store {
	return &Store{
		tasks:  make(map[int]models.Task),
		nextID: 0,
	}
}
func TestCreateTask(t *testing.T) {
	store := newTestStore()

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
				t.Fatalf("expected no error, got: %v", err)
			}
			if task.ID != tc.expectedID {
				t.Fatalf("expected id for created task == %d, got: %d", tc.expectedID, task.ID)
			}
			if task.Title != tc.task.Title || task.Description != tc.task.Description || task.IsDone != tc.task.IsDone {
				t.Fatalf("expected to be created task: %v, got: %v", tc.task, task)
			}
		})
	}
}

func TestCreateTaskConcurrently(t *testing.T) {
	store := newTestStore()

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
		t.Fatalf("create_task_concurrently: expected len(store.tasks) == 2, got: %v", len(store.tasks))
	}
}

func TestDeleteTask(t *testing.T) {
	store := newTestStore()

	tests := map[string]struct {
		id      int
		wantErr bool
	}{
		"successful_task_delete":   {id: 0, wantErr: false},
		"unsuccessful_task_delete": {id: 99, wantErr: true},
	}

	_, err := store.Create(models.CreateOrUpdateTaskReqParams{
		Title:       "Task1",
		Description: "Description1",
		IsDone:      false,
	})
	if err != nil {
		t.Fatalf("delete_task: expected no error, got: %v", err)
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			err := store.Delete(tc.id)
			if tc.wantErr == false && err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if tc.wantErr == true && err == nil {
				t.Fatalf("expected error, got none")
			}
		})
	}
}

func TestGetTask(t *testing.T) {
	store := newTestStore()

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

	_, err := store.Create(models.CreateOrUpdateTaskReqParams{
		Title:       "Task1",
		Description: "Description1",
		IsDone:      false,
	})
	if err != nil {
		t.Fatalf("get_task: expected no error, got: %v", err)
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			task, exists := store.GetByID(tc.id)
			if exists != tc.exists {
				t.Fatalf("expected task existence to be: %v, got: %v", tc.exists, exists)
			}
			if task != tc.expectedTask {
				t.Fatalf("expected task to be equal to: %v, got: %v", tc.expectedTask, task)
			}
		})
	}

}

func TestGetAllTasks(t *testing.T) {
	store := newTestStore()
	for i := range 10 {
		_, err := store.Create(models.CreateOrUpdateTaskReqParams{
			Title:       fmt.Sprintf("Task %d", i),
			Description: fmt.Sprintf("Description %d", i),
			IsDone:      i%2 == 0,
		})
		if err != nil {
			t.Fatalf("get_all_tasks: expected no error, got: %v", err)
		}
	}

	t.Run("get_all_existing_tasks", func(t *testing.T) {
		tasks := store.GetAll()
		if len(tasks) != 10 {
			t.Fatalf("expected len(tasks) == 10, got: %d", len(tasks))
		}
	})
}

func TestUpdateTask(t *testing.T) {
	store := newTestStore()

	_, err := store.Create(models.CreateOrUpdateTaskReqParams{
		Title:       "Task1",
		Description: "Description1",
		IsDone:      false,
	})
	if err != nil {
		t.Fatalf("update_task: expected no error, got: %v", err)
	}

	updatedTask := models.CreateOrUpdateTaskReqParams{
		Title:       "Updated Title",
		Description: "Updated Description",
		IsDone:      true,
	}

	t.Run("update_existing_task", func(t *testing.T) {
		newTask, err := store.Update(0, updatedTask)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if newTask.ID != 0 {
			t.Fatalf("expected id to remain 0, got: %d", newTask.ID)
		}
		if newTask.Title != updatedTask.Title || newTask.Description != updatedTask.Description || newTask.IsDone != updatedTask.IsDone {
			t.Fatalf("updated task fields mismatch: want=%v got=%v", updatedTask, newTask)
		}

		storedTask, ok := store.GetByID(0)
		if !ok {
			t.Fatalf("expected task to exist after update")
		}
		if storedTask != newTask {
			t.Fatalf("stored task does not match updated task: want=%v got=%v", newTask, storedTask)
		}
	})

	t.Run("update_non_existing_task", func(t *testing.T) {
		_, err := store.Update(109, updatedTask)
		if err == nil {
			t.Fatal("expected err, got none")
		}

		if _, ok := store.GetByID(109); ok {
			t.Fatalf("expected no task at id 109 after failed update")
		}
	})
}

func TestPatchTask(t *testing.T) {
	store := NewStore()

	oldTask, err := store.Create(models.CreateOrUpdateTaskReqParams{
		Title:       "Task1",
		Description: "Description1",
		IsDone:      false,
	})
	if err != nil {
		t.Fatalf("patch_task: expected no error, got: %v", err)
	}

	t.Run("patch_existing_task", func(t *testing.T) {
		isDone := true
		updatedTask, err := store.Patch(0, models.PatchTaskReqParams{Title: nil, Description: nil, IsDone: &isDone})
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if oldTask.Title != updatedTask.Title || oldTask.Description != updatedTask.Description {
			t.Fatalf("patched task Title and Description fields mismatch: want=%v got=%v", oldTask, updatedTask)
		}
		if oldTask.IsDone == updatedTask.IsDone {
			t.Fatalf("patched task IsDone field mismatch: want isDone == %v got: %v", isDone, updatedTask.IsDone)
		}
		if updatedTask.ID != 0 {
			t.Fatalf("expected id to remain 0, got: %d", oldTask.ID)
		}

		storedTask, ok := store.GetByID(0)
		if !ok {
			t.Fatalf("expected task to exist after update")
		}
		if storedTask != updatedTask {
			t.Fatalf("stored task does not match updated task: want=%v got=%v", oldTask, storedTask)
		}
	})

	t.Run("patch_non_existing_task", func(t *testing.T) {
		_, err := store.Patch(109, models.PatchTaskReqParams{})
		if err == nil {
			t.Fatal("expected err, got none")
		}

		if _, ok := store.GetByID(109); ok {
			t.Fatalf("expected no task at id 109 after failed patch")
		}

	})

}
