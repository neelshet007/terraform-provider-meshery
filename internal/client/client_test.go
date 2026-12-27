package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEnvironmentCRUD(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/environments":
			var p EnvironmentPayload
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				t.Errorf("decode payload: %v", err)
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(Environment{
				ID:             "env-1",
				Name:           p.Name,
				Description:    p.Description,
				OrganizationID: p.OrgID,
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/environments/env-1":
			_ = json.NewEncoder(w).Encode(Environment{
				ID:             "env-1",
				Name:           "staging",
				Description:    "staging env",
				OrganizationID: "org-1",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/environments/missing":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPut && r.URL.Path == "/api/environments/env-1":
			_ = json.NewEncoder(w).Encode(Environment{
				ID:             "env-1",
				Name:           "prod",
				Description:    "updated",
				OrganizationID: "org-1",
			})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/environments/env-1":
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer srv.Close()

	c := New(srv.URL, "test-token")
	ctx := context.Background()

	env, err := c.CreateEnvironment(ctx, EnvironmentPayload{Name: "staging", Description: "staging env", OrgID: "org-1"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if env.ID != "env-1" || gotAuth != "Bearer test-token" {
		t.Fatalf("got env=%+v auth=%q", env, gotAuth)
	}

	got, err := c.GetEnvironment(ctx, "env-1", "org-1")
	if err != nil || got.Name != "staging" {
		t.Fatalf("get: env=%+v err=%v", got, err)
	}

	if _, err := c.GetEnvironment(ctx, "missing", "org-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	updated, err := c.UpdateEnvironment(ctx, "env-1", EnvironmentPayload{Name: "prod", Description: "updated", OrgID: "org-1"})
	if err != nil || updated.Name != "prod" {
		t.Fatalf("update: env=%+v err=%v", updated, err)
	}

	if err := c.DeleteEnvironment(ctx, "env-1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestWorkspaceCRUD(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/workspaces":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(Workspace{ID: "ws-1", Name: "team", OrganizationID: "org-1"})
		case r.Method == http.MethodGet && r.URL.Path == "/api/workspaces/ws-1":
			_ = json.NewEncoder(w).Encode(Workspace{ID: "ws-1", Name: "team", OrganizationID: "org-1"})
		case r.Method == http.MethodPut && r.URL.Path == "/api/workspaces/ws-1":
			_ = json.NewEncoder(w).Encode(Workspace{ID: "ws-1", Name: "platform", OrganizationID: "org-1"})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/workspaces/ws-1":
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer srv.Close()

	c := New(srv.URL, "")
	ctx := context.Background()

	ws, err := c.CreateWorkspace(ctx, WorkspacePayload{Name: "team", OrganizationID: "org-1"})
	if err != nil || ws.ID != "ws-1" {
		t.Fatalf("create: ws=%+v err=%v", ws, err)
	}

	got, err := c.GetWorkspace(ctx, "ws-1", "org-1")
	if err != nil || got.Name != "team" {
		t.Fatalf("get: ws=%+v err=%v", got, err)
	}

	updated, err := c.UpdateWorkspace(ctx, "ws-1", WorkspacePayload{Name: "platform", OrganizationID: "org-1"})
	if err != nil || updated.Name != "platform" {
		t.Fatalf("update: ws=%+v err=%v", updated, err)
	}

	if err := c.DeleteWorkspace(ctx, "ws-1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
