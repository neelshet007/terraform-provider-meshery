package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrNotFound is returned when the server answers 404.
var ErrNotFound = errors.New("resource not found")

type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type Environment struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	OrganizationID string `json:"organization_id"`
}

type EnvironmentPayload struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	OrgID       string `json:"orgId"`
}

type Workspace struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	OrganizationID string `json:"organization_id"`
}

type WorkspacePayload struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	OrganizationID string `json:"organization_id"`
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s returned %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	if out != nil && len(respBody) > 0 {
		return json.Unmarshal(respBody, out)
	}
	return nil
}

func (c *Client) CreateEnvironment(ctx context.Context, p EnvironmentPayload) (*Environment, error) {
	var env Environment
	if err := c.do(ctx, http.MethodPost, "/api/environments", p, &env); err != nil {
		return nil, err
	}
	return &env, nil
}

func (c *Client) GetEnvironment(ctx context.Context, id, orgID string) (*Environment, error) {
	var env Environment
	path := "/api/environments/" + url.PathEscape(id)
	if orgID != "" {
		path += "?orgId=" + url.QueryEscape(orgID)
	}
	if err := c.do(ctx, http.MethodGet, path, nil, &env); err != nil {
		return nil, err
	}
	return &env, nil
}

func (c *Client) UpdateEnvironment(ctx context.Context, id string, p EnvironmentPayload) (*Environment, error) {
	var env Environment
	path := "/api/environments/" + url.PathEscape(id)
	if err := c.do(ctx, http.MethodPut, path, p, &env); err != nil {
		return nil, err
	}
	return &env, nil
}

func (c *Client) DeleteEnvironment(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/api/environments/"+url.PathEscape(id), nil, nil)
}

func (c *Client) CreateWorkspace(ctx context.Context, p WorkspacePayload) (*Workspace, error) {
	var ws Workspace
	if err := c.do(ctx, http.MethodPost, "/api/workspaces", p, &ws); err != nil {
		return nil, err
	}
	return &ws, nil
}

func (c *Client) GetWorkspace(ctx context.Context, id, orgID string) (*Workspace, error) {
	var ws Workspace
	path := "/api/workspaces/" + url.PathEscape(id)
	if orgID != "" {
		path += "?orgId=" + url.QueryEscape(orgID)
	}
	if err := c.do(ctx, http.MethodGet, path, nil, &ws); err != nil {
		return nil, err
	}
	return &ws, nil
}

func (c *Client) UpdateWorkspace(ctx context.Context, id string, p WorkspacePayload) (*Workspace, error) {
	var ws Workspace
	path := "/api/workspaces/" + url.PathEscape(id)
	if err := c.do(ctx, http.MethodPut, path, p, &ws); err != nil {
		return nil, err
	}
	return &ws, nil
}

func (c *Client) DeleteWorkspace(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/api/workspaces/"+url.PathEscape(id), nil, nil)
}
