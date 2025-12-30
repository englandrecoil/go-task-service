package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/englandrecoil/go-ecom-tech/internal/models"
	"github.com/englandrecoil/go-ecom-tech/internal/store"
)

func TestHandlerCreateTask(t *testing.T) {
	apiCfg := ApiConfig{
		Store: store.NewStore(),
	}

	tests := map[string]struct {
		expectedCode     int
		expectedRespBody models.Task
		expectedError    string
		RequestBody      any
	}{
		"successfully_created_task": {
			expectedCode: http.StatusCreated,
			expectedRespBody: models.Task{
				ID:          0,
				Title:       "Title1",
				Description: "Description1",
				IsDone:      false,
			},
			expectedError: "",
			RequestBody: models.CreateOrUpdateTaskReqParams{
				Title:       "Title1",
				Description: "Description1",
				IsDone:      false,
			},
		},
		"invalid_request_body": {
			expectedCode:     http.StatusBadRequest,
			expectedRespBody: models.Task{},
			expectedError:    "invalid request body",
			RequestBody:      "{malformed json",
		},
		"empty_title": {
			expectedCode:     http.StatusBadRequest,
			expectedRespBody: models.Task{},
			expectedError:    "invalid request body: missing title",
			RequestBody:      models.CreateOrUpdateTaskReqParams{Title: ""},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			jsonData, err := json.Marshal(tc.RequestBody)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			apiCfg.HandlerCreateTask(rr, req)

			if rr.Code != tc.expectedCode {
				t.Fatalf("expected response code: %v, got: %v", tc.expectedCode, rr.Code)
			}

			// if error is expected => check only error message, not resp body (models.Task{})
			if tc.expectedCode >= 400 {
				if !strings.Contains(rr.Body.String(), tc.expectedError) {
					t.Errorf("expected error message: %v, got: %v", tc.expectedError, rr.Body.String())
				}
			} else {
				respData := models.Task{}
				if err := json.Unmarshal(rr.Body.Bytes(), &respData); err != nil {
					t.Fatal(err)
				}
				if respData != tc.expectedRespBody {
					t.Fatalf("expected body: %v, got: %v", tc.expectedRespBody, respData)
				}
			}
		})
	}
}

func TestHandlerUpdateTask(t *testing.T) {
	apiCfg := ApiConfig{
		Store: store.NewStore(),
	}

	_, err := apiCfg.Store.Create(models.CreateOrUpdateTaskReqParams{
		Title:       "Task1",
		Description: "Description1",
		IsDone:      false,
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	tests := map[string]struct {
		expectedCode     int
		expectedRespBody models.Task
		id               string
		expectedError    string
		RequestBody      any
	}{
		"successfully_updated_task": {
			expectedCode: http.StatusOK,
			expectedRespBody: models.Task{
				ID:          0,
				Title:       "Updated Title",
				Description: "Updated Description",
				IsDone:      true,
			},
			id:            "0",
			expectedError: "",
			RequestBody: models.CreateOrUpdateTaskReqParams{
				Title:       "Updated Title",
				Description: "Updated Description",
				IsDone:      true,
			},
		},
		"invalid_request_body": {
			expectedCode:     http.StatusBadRequest,
			expectedRespBody: models.Task{},
			id:               "0",
			expectedError:    "invalid request body",
			RequestBody:      "{malformed json",
		},
		"invalid_id_type": {
			expectedCode:     http.StatusBadRequest,
			expectedRespBody: models.Task{},
			id:               "badID",
			expectedError:    "invalid resource identifier (id) type",
			RequestBody: models.CreateOrUpdateTaskReqParams{
				Title: "Updated Title",
			},
		},
		"empty_title": {
			expectedCode:     http.StatusBadRequest,
			expectedRespBody: models.Task{},
			id:               "0",
			expectedError:    "invalid request body: missing title",
			RequestBody:      models.CreateOrUpdateTaskReqParams{Title: ""},
		},
		"task_not_found": {
			expectedCode:     http.StatusNotFound,
			expectedRespBody: models.Task{},
			id:               "99",
			expectedError:    "task with provided id not found",
			RequestBody: models.CreateOrUpdateTaskReqParams{
				Title:       "Updated Title",
				Description: "Updated Description",
				IsDone:      true,
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			jsonData, err := json.Marshal(tc.RequestBody)
			if err != nil {
				t.Error(err)
			}

			rr := httptest.NewRecorder()
			req := httptest.NewRequest("PUT", "/todos/", bytes.NewBuffer(jsonData))
			req.SetPathValue("id", fmt.Sprint(tc.id))
			req.Header.Set("Content-Type", "application/json")

			apiCfg.HandlerUpdateTask(rr, req)

			if rr.Code != tc.expectedCode {
				t.Fatalf("expected response code: %v, got: %v", tc.expectedCode, rr.Code)
			}

			if tc.expectedCode >= 400 {
				if !strings.Contains(rr.Body.String(), tc.expectedError) {
					t.Errorf("expected error message: %v, got: %v", tc.expectedError, rr.Body.String())
				}
			} else {
				respData := models.Task{}
				if err := json.Unmarshal(rr.Body.Bytes(), &respData); err != nil {
					t.Error(err)
				}
				if respData != tc.expectedRespBody {
					t.Fatalf("expected body: %v, got: %v", tc.expectedRespBody, respData)
				}
			}
		})
	}

}

func TestHandlerDeleteTask(t *testing.T) {
	apiCfg := ApiConfig{
		Store: store.NewStore(),
	}

	_, err := apiCfg.Store.Create(models.CreateOrUpdateTaskReqParams{
		Title:       "Task1",
		Description: "Description1",
		IsDone:      false,
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	tests := map[string]struct {
		expectedCode  int
		id            string
		expectedError string
	}{
		"successful_deleted_task": {
			expectedCode:  http.StatusNoContent,
			id:            "0",
			expectedError: "",
		},
		"invalid_id_type": {
			expectedCode:  http.StatusBadRequest,
			id:            "badID",
			expectedError: "invalid resource identifier (id) type",
		},
		"task_not_found": {
			expectedCode:  http.StatusNotFound,
			id:            "90",
			expectedError: "task with provided id not found",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			req := httptest.NewRequest("DELETE", "/todos/", nil)
			req.SetPathValue("id", fmt.Sprint(tc.id))
			req.Header.Set("Content-Type", "application/json")

			apiCfg.HandlerDeleteTask(rr, req)

			if rr.Code != tc.expectedCode {
				t.Fatalf("expected response code: %v, got: %v", tc.expectedCode, rr.Code)
			}

			if tc.expectedCode >= 400 {
				if !strings.Contains(rr.Body.String(), tc.expectedError) {
					t.Errorf("expected error message: %v, got: %v", tc.expectedError, rr.Body.String())
				}
			} else {
				if rr.Body.Len() != 0 {
					t.Errorf("expected len(body) == 0, got: %d", rr.Body.Len())
				}
			}
		})
	}

}
