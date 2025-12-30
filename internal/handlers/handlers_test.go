package handlers

import (
	"bytes"
	"encoding/json"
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
			RequestBody:      "malformed json",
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
