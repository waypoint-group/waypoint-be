//go:build integration

package integration

import (
	"fmt"
	"os"
	"testing"

	"github.com/waypoint-group/waypoint-be/internal/waypoint"
	"github.com/waypoint-group/waypoint-be/tests/testlib"
)

var testEnv *testlib.TestEnvironment

func TestMain(m *testing.M) {
	testEnv = testlib.NewEnvironment()

	code := m.Run()
	if err := testEnv.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "close test environment: %v\n", err)
		code = 1
	}
	os.Exit(code)
}

func newWaypoint(t *testing.T) *testlib.TestWaypoint {
	t.Helper()

	cfg := waypoint.Config{
		JWT: keycloak(t).JWTConfig,
		// Always migrate in tests.
		Migrate: true,
	}

	w, err := testEnv.CreateWaypointInstance(&cfg)
	if err != nil {
		t.Fatalf("start Waypoint: %v", err)
	}

	t.Cleanup(func() {
		if err := w.Close(); err != nil {
			t.Errorf("close Waypoint fixture: %v", err)
		}
	})

	return w
}

func keycloak(t *testing.T) *testlib.Keycloak {
	t.Helper()
	kc, err := testEnv.Keycloak()
	if err != nil {
		t.Fatalf("start Keycloak: %v", err)
	}
	return kc
}
