//go:build integration

// Package testlib provides integration testing utilities for the waypoint backend.
package testlib

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/waypoint-group/waypoint-be/internal/waypoint"
)

// TestEnvironment owns shared containers.
//
// Close it after every instance has closed.
type TestEnvironment struct {
	postgres *lazyContainer[*Postgres]
	keycloak *lazyContainer[*Keycloak]
}

// NewEnvironment creates a test suite owner without starting any containers.
//
// Containers for any given resource are started on first use.
func NewEnvironment() *TestEnvironment {
	return &TestEnvironment{
		postgres: newLazyContainer(NewPostgres),
		keycloak: newLazyContainer(NewKeycloak),
	}
}

func (e *TestEnvironment) Postgres() (*Postgres, error) {
	return e.postgres.get()
}

func (e *TestEnvironment) Keycloak() (*Keycloak, error) {
	return e.keycloak.get()
}

func (e *TestEnvironment) CreateWaypointInstance(cfg *waypoint.Config) (*TestWaypoint, error) {
	if cfg == nil {
		return nil, errors.New("waypoint configuration is required")
	}

	postgres, err := e.Postgres()
	if err != nil {
		return nil, fmt.Errorf("start PostgreSQL: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	database, err := postgres.CreateDatabase(ctx)
	if err != nil {
		return nil, err
	}

	w := &TestWaypoint{database: database}
	instanceCfg := *cfg
	instanceCfg.DatabaseURL = database.URL
	w.waypoint, err = waypoint.New(&instanceCfg)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("failed to run Waypoint: %w", err), w.Close())
	}
	w.apiServer = httptest.NewServer(w.waypoint.Handler)
	return w, nil
}

func (e *TestEnvironment) Close() error {
	// Terminate independently so the two 30-second cleanup budgets overlap.
	keycloakDone := make(chan error, 1)
	go func() { keycloakDone <- e.keycloak.stop() }()
	postgresErr := e.postgres.stop()
	return errors.Join(postgresErr, <-keycloakDone)
}

type TestWaypoint struct {
	database  *TestDatabase
	waypoint  *waypoint.Waypoint
	apiServer *httptest.Server
}

func (w *TestWaypoint) Client() *http.Client {
	return w.apiServer.Client()
}

func (w *TestWaypoint) Request(
	ctx context.Context, method string, route string, body io.Reader,
) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, method, w.apiServer.URL+route, body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	return w.Client().Do(request)
}

func (w *TestWaypoint) RequestWithAccessToken(
	ctx context.Context, method string, route string, body io.Reader, accessToken string,
) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, method, w.apiServer.URL+route, body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+accessToken)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	return w.Client().Do(request)
}

func (w *TestWaypoint) Close() error {
	if w.apiServer != nil {
		w.apiServer.Close()
	}
	if w.waypoint != nil {
		w.waypoint.Close()
	}
	if w.database != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return w.database.Close(ctx)
	}
	return nil
}
