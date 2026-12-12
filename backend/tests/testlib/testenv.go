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
	"net/url"
	"time"

	"github.com/waypoint-group/waypoint-be/internal/db"
	"github.com/waypoint-group/waypoint-be/internal/waypoint"
)

// TestEnvironment owns shared services. Close it once after all fixtures close.
type TestEnvironment struct {
	postgres *Postgres
	keycloak *Keycloak
}

// NewEnvironment starts dependencies before the suite runs.
func NewEnvironment() (*TestEnvironment, error) {
	var err error

	e := &TestEnvironment{}

	keycloak := make(chan struct {
		container *Keycloak
		err       error
	}, 1)
	go func() {
		kc, err := NewKeycloak()
		keycloak <- struct {
			container *Keycloak
			err       error
		}{kc, err}
	}()

	e.postgres, err = NewPostgres()
	if err != nil {
		err = fmt.Errorf("start PostgreSQL: %w", err)
	}

	keycloakResult := <-keycloak
	e.keycloak = keycloakResult.container
	if keycloakResult.err != nil {
		err = errors.Join(err, fmt.Errorf("start Keycloak: %w", keycloakResult.err))
	}
	if err != nil {
		return nil, errors.Join(err, e.Close())
	}

	return e, nil
}

func (e *TestEnvironment) Keycloak() *Keycloak { return e.keycloak }

// CreateWaypointFixture owns a fresh migrated database, application, and server.
//
// The caller must close the fixture before closing the environment.
func (e *TestEnvironment) CreateWaypointFixture() (*TestWaypoint, error) {
	w := &TestWaypoint{}
	appCfg := waypoint.Config{
		JWT: e.keycloak.JWTConfig,
		// Always migrate in integration tests.
		Migrate: true,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	var err error

	w.database, err = e.postgres.CreateDatabase(ctx)
	if err != nil {
		return nil, err
	}

	databaseURL, err := url.Parse(w.database.URL)
	if err != nil {
		return nil, errors.Join(err, w.Close())
	}

	appCfg.DatabaseURL = databaseURL.String()

	w.waypoint, err = waypoint.New(&appCfg)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("failed to run Waypoint: %w", err), w.Close())
	}

	w.apiServer = httptest.NewServer(w.waypoint.Handler)
	return w, nil
}

func (e *TestEnvironment) Close() error {
	keycloakErr := make(chan error, 1)
	go func() {
		var err error
		if e.keycloak != nil {
			err = e.keycloak.stop()
		}
		keycloakErr <- err
	}()

	var postgresErr error
	if e.postgres != nil {
		postgresErr = e.postgres.stop()
	}

	return errors.Join(postgresErr, <-keycloakErr)
}

type TestWaypoint struct {
	database  *TestDatabase
	waypoint  *waypoint.Waypoint
	apiServer *httptest.Server
}

// Database returns the application database owned by this fixture.
func (w *TestWaypoint) Database() *db.Database { return w.waypoint.Database }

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
