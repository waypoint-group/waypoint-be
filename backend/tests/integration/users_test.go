//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"uuid"

	"github.com/waypoint-group/waypoint-be/internal/api"
	userapi "github.com/waypoint-group/waypoint-be/internal/user"

	"github.com/waypoint-group/waypoint-be/tests/testlib"
)

func TestUsers_Create(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	created := createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada Lovelace")
	// Make sure new user's info can be queried through the API.
	assertUsers(t, uut, []api.UserResponse{created})
}

func TestUsers_CreateDuplicateUserName(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	created := createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token, err := testEnv.Keycloak().AccessToken(t.Context(), "linked-ada", "test-password")
	if err != nil {
		t.Fatalf("log into Keycloak: %v", err)
	}

	response, err := uut.RequestWithAccessToken(t.Context(), http.MethodPost, "/users",
		strings.NewReader(`{"user_name":"ada","display_name":"Another Ada"}`), token)
	if err != nil {
		t.Fatalf("register duplicate user name: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusConflict ||
		strings.TrimSpace(string(body)) != "user name already in use" {
		t.Fatalf("expected user name conflict, got %d: %s", response.StatusCode, body)
	}

	assertUsers(t, uut, []api.UserResponse{created})

	// A conflict must leave the second identity available for registration.
	createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
}

func TestUsers_CreateDuplicateIdentity(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	created := createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada Lovelace")
	token, err := testEnv.Keycloak().AccessToken(t.Context(), "ada", "test-password")
	if err != nil {
		t.Fatalf("log into Keycloak: %v", err)
	}

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		"/users",
		strings.NewReader(
			`{"user_name":"another-profile","display_name":"Another Profile"}`,
		),
		token,
	)
	if err != nil {
		t.Fatalf("repeat registration: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusConflict {
		body, err := io.ReadAll(response.Body)
		if err == nil {
			t.Logf("response body: %s", string(body))
		}
		t.Fatalf("expected status 409, got %d", response.StatusCode)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read conflict response: %v", err)
	}
	if got := strings.TrimSpace(string(body)); got != "email already in use" {
		t.Errorf("expected email conflict, got %q", got)
	}

	// The failed registration must roll back the second profile.
	assertUsers(t, uut, []api.UserResponse{created})

	meResponse, err := uut.RequestWithAccessToken(t.Context(), http.MethodGet, "/me", nil, token)
	if err != nil {
		t.Fatalf("get original profile: %v", err)
	}
	defer func() { _ = meResponse.Body.Close() }()

	if meResponse.StatusCode != http.StatusOK {
		body, err := io.ReadAll(response.Body)
		if err == nil {
			t.Logf("response body: %s", string(body))
		}
		t.Fatalf("expected status 200, got %d", meResponse.StatusCode)
	}

	var profile api.MeResponse
	if err := json.NewDecoder(meResponse.Body).Decode(&profile); err != nil {
		t.Fatalf("decode profile: %v", err)
	}

	if profile.User.ID != created.ID {
		t.Errorf("expected original profile %s, got %s", created.ID, profile.User.ID)
	}
}

func TestUsers_Get(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	created := createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada Lovelace")
	response, err := uut.Request(t.Context(), http.MethodGet, "/users/"+created.ID, nil)
	if err != nil {
		t.Fatalf("failed to get user: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		body, err := io.ReadAll(response.Body)
		if err == nil {
			t.Logf("response body: %s", string(body))
		}
		t.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	var get api.UserResponse
	if err := json.NewDecoder(response.Body).Decode(&get); err != nil {
		t.Fatalf("failed to decode user: %v", err)
	}

	same := get.ID == created.ID &&
		get.Email == created.Email &&
		get.UserName == created.UserName &&
		get.DisplayName == created.DisplayName &&
		get.CreatedAt.Equal(created.CreatedAt)
	if !same {
		t.Errorf("expected user %+v, got %+v", created, get)
	}
}

func TestUsers_GetMissing(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	response, err := uut.Request(t.Context(), http.MethodGet, "/users/"+uuid.New().String(), nil)
	if err != nil {
		t.Fatalf("failed to get missing user: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusNotFound {
		body, err := io.ReadAll(response.Body)
		if err == nil {
			t.Logf("response body: %s", string(body))
		}
		t.Errorf("expected status 404, got %d", response.StatusCode)
	}
}

func TestUsers_GetInvalidID(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	response, err := uut.Request(t.Context(), http.MethodGet, "/users/not-a-uuid", nil)
	if err != nil {
		t.Fatalf("failed to get user with invalid ID: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusBadRequest {
		body, err := io.ReadAll(response.Body)
		if err == nil {
			t.Logf("response body: %s", string(body))
		}
		t.Fatalf("expected status 400, got %d", response.StatusCode)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("failed to read error response: %v", err)
	}
	if got := strings.TrimSpace(string(body)); got != "invalid request parameters" {
		t.Errorf("expected error %q, got %q", "invalid request parameters", got)
	}
}

func TestUsers_List(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	ada := createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada Lovelace")
	linkedAda := createTestUserChecked(
		t,
		uut,
		"linked-ada@example.com",
		"linked-ada",
		"Ada Lovelace",
	)
	assertUsers(t, uut, []api.UserResponse{ada, linkedAda})
}

func TestUsers_DeleteExistingUserMissingAuthorization(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	owner := createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	response, err := uut.Request(t.Context(), http.MethodDelete, "/users/"+owner.ID, nil)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusUnauthorized {
		payload, _ := io.ReadAll(response.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusUnauthorized,
			response.StatusCode,
			payload,
		)
	}
}

func TestUsers_DeleteInvalidID(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	_ = createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodDelete,
		"/users/invalid",
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusBadRequest,
			response.StatusCode,
			payload,
		)
	}
	if got := strings.TrimSpace(string(payload)); got != "invalid request parameters" {
		t.Fatalf("expected error %q, got %q", "invalid request parameters", got)
	}
}

func TestUsers_DeleteOtherUser(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	_ = createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	other := createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
	token := workspaceToken(t, "ada")
	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodDelete,
		"/users/"+other.ID,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusForbidden,
			response.StatusCode,
			payload,
		)
	}
	if got := strings.TrimSpace(string(payload)); got != userapi.ErrForbidden.Error() {
		t.Fatalf("expected error %q, got %q", userapi.ErrForbidden, got)
	}
}

func TestUsers_DeleteMissingUser(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	_ = createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodDelete,
		"/users/"+uuid.NewV7().String(),
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusForbidden,
			response.StatusCode,
			payload,
		)
	}
	if got := strings.TrimSpace(string(payload)); got != userapi.ErrForbidden.Error() {
		t.Fatalf("expected error %q, got %q", userapi.ErrForbidden, got)
	}
}

func TestUsers_Delete(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	owner := createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	other := createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
	token := workspaceToken(t, "ada")
	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodDelete,
		"/users/"+owner.ID,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusNoContent,
			response.StatusCode,
			payload,
		)
	}
	if len(payload) != 0 {
		t.Fatalf("expected empty body, got %s", payload)
	}
	assertUsers(t, uut, []api.UserResponse{other})
}

func createTestUserChecked(
	t *testing.T,
	uut *testlib.TestWaypoint,
	email,
	userName,
	displayName string,
) api.UserResponse {
	t.Helper()

	body, err := json.Marshal(api.CreateUserRequest{UserName: userName, DisplayName: displayName})
	if err != nil {
		t.Fatalf("failed to encode user: %v", err)
	}

	token, err := testEnv.Keycloak().AccessToken(t.Context(), userName, "test-password")
	if err != nil {
		t.Fatalf("log into Keycloak: %v", err)
	}

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		"/users",
		bytes.NewReader(body),
		token,
	)
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusCreated {
		body, err := io.ReadAll(response.Body)
		if err == nil {
			t.Logf("response body: %s", string(body))
		}
		t.Fatalf("expected status 201, got %d", response.StatusCode)
	}
	if got := response.Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("expected JSON content type, got %q", got)
	}

	var user api.UserResponse
	if err := json.NewDecoder(response.Body).Decode(&user); err != nil {
		t.Fatalf("failed to decode created user: %v", err)
	}
	if _, err := uuid.Parse(user.ID); err != nil {
		t.Errorf("expected a valid user UUID, got %q: %v", user.ID, err)
	}
	if user.Email != email || user.UserName != userName || user.DisplayName != displayName {
		t.Errorf(
			"expected email %q, user name %q, and display name %q, got %+v",
			email,
			userName,
			displayName,
			user,
		)
	}
	if user.CreatedAt.IsZero() {
		t.Error("expected a nonzero creation timestamp")
	}

	return user
}

func assertUsers(t *testing.T, uut *testlib.TestWaypoint, want []api.UserResponse) {
	t.Helper()

	response, err := uut.Request(t.Context(), http.MethodGet, "/users", nil)
	if err != nil {
		t.Fatalf("failed to list users: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		body, err := io.ReadAll(response.Body)
		if err == nil {
			t.Logf("response body: %s", string(body))
		}
		t.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	var list api.ListUsersResponse
	if err := json.NewDecoder(response.Body).Decode(&list); err != nil {
		t.Fatalf("failed to decode users: %v", err)
	}

	if len(list.Users) != len(want) {
		t.Fatalf("expected %d users, got %d: %+v", len(want), len(list.Users), list.Users)
	}

	for i, user := range list.Users {
		same := user.ID == want[i].ID &&
			user.Email == want[i].Email &&
			user.UserName == want[i].UserName &&
			user.DisplayName == want[i].DisplayName &&
			user.CreatedAt.Equal(want[i].CreatedAt)
		if !same {
			t.Errorf("expected user at index %d to be %+v, got %+v", i, want[i], user)
		}
	}
}

func TestUsers_CreateBlankUserName(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	token := workspaceToken(t, "ada")
	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		"/users",
		strings.NewReader(`{"user_name":"  ","display_name":"Ada"}`),
		token,
	)
	if err != nil {
		t.Fatalf("register invalid user: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d: %s", response.StatusCode, body)
	}
	if got := strings.TrimSpace(string(body)); got != "invalid request body: invalid user name" {
		t.Errorf("unexpected validation error: %q", got)
	}

	assertUsers(t, uut, nil)
}

func TestUsers_CreateBlankDisplayName(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	token := workspaceToken(t, "ada")
	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		"/users",
		strings.NewReader(`{"user_name":"ada","display_name":"  "}`),
		token,
	)
	if err != nil {
		t.Fatalf("register invalid user: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d: %s", response.StatusCode, body)
	}
	if got := strings.TrimSpace(string(body)); got != "invalid request body: invalid display name" {
		t.Errorf("unexpected validation error: %q", got)
	}

	assertUsers(t, uut, nil)
}

func TestUsers_ListEmpty(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	assertUsers(t, uut, nil)
}

func userCredentials(t *testing.T, email, name, subject string) userapi.UserCredentials {
	t.Helper()
	identity, err := userapi.NewExternalIdentity("https://issuer.example/", subject)
	if err != nil {
		t.Fatal(err)
	}
	return userapi.UserCredentials{
		Email:       email,
		UserName:    name,
		DisplayName: "Ada",
		Identity:    identity,
	}
}

func TestUsersIdentityFailureRollsBackProfile(t *testing.T) {
	t.Parallel()
	w := newWaypoint(t)
	service := userapi.NewService(w.Database())
	first, err := service.RegisterUser(
		t.Context(),
		userCredentials(t, "first@example.com", "first", "same"),
	)
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.RegisterUser(
		t.Context(),
		userCredentials(t, "second@example.com", "second", "same"),
	)
	if result != nil || !errors.Is(err, userapi.ErrIdentityTaken) {
		t.Fatalf("expected identity conflict: %v %v", result, err)
	}
	users, err := service.ListUsers(t.Context())
	if err != nil || len(users) != 1 || users[0].ID != first.ID {
		t.Fatalf("profile leaked: %v %v", users, err)
	}
	resolved, err := service.ReadUserByIdentity(t.Context(), "https://issuer.example/", "same")
	if err != nil || resolved.ID != first.ID {
		t.Fatalf("identity replaced: %v %v", resolved, err)
	}
}

func TestUsersConcurrentRegistration(t *testing.T) {
	t.Parallel()

	for range 10 {
		w := newWaypoint(t)

		service := userapi.NewService(w.Database())
		inputs := []userapi.UserCredentials{
			userCredentials(t, "one@example.com", "first", "same"),
			userCredentials(t, "two@example.com", "second", "same"),
		}
		start := make(chan struct{})
		results := make(chan error, 2)

		var wg sync.WaitGroup
		for _, input := range inputs {
			wg.Go(
				func() {
					<-start
					_, err := service.RegisterUser(t.Context(), input)
					results <- err
				},
			)
		}
		close(start)
		wg.Wait()

		close(results)
		success, conflict := 0, 0

		for err := range results {
			if err == nil {
				success++
			} else if errors.Is(err, userapi.ErrIdentityTaken) {
				conflict++
			} else {
				t.Fatal(err)
			}
		}

		if success != 1 || conflict != 1 {
			t.Fatalf("success=%d conflict=%d", success, conflict)
		}

		users, err := service.ListUsers(t.Context())
		if err != nil || len(users) != 1 {
			t.Fatalf("expected one user: %v %v", users, err)
		}
	}
}
