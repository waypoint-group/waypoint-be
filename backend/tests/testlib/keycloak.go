//go:build integration

package testlib

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/waypoint-group/waypoint-be/internal/authn"
)

//go:embed testdata/waypoint-test-realm.json
var waypointRealm []byte

type Keycloak struct {
	container *testcontainers.DockerContainer

	URL        string
	JWTConfig  authn.JWTConfig
	cancelKeys context.CancelFunc
}

func NewKeycloak() (*Keycloak, error) {
	parent, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	keycloakPort := "8080/tcp"
	waypointRealmPath := "/realms/waypoint"
	waypointAudience := "waypoint-api"

	container, err := testcontainers.Run(
		parent,
		"quay.io/keycloak/keycloak:26.7.3",
		testcontainers.WithCmd("start-dev", "--import-realm"),
		testcontainers.WithExposedPorts(keycloakPort),
		testcontainers.WithFiles(testcontainers.ContainerFile{
			ContainerFilePath: "/opt/keycloak/data/import/waypoint-realm.json",
			Reader:            bytes.NewReader(waypointRealm),
			FileMode:          0o644, // rw-r--r--
		}),
		testcontainers.WithWaitStrategy(
			wait.ForHTTP(waypointRealmPath+"/.well-known/openid-configuration").
				WithPort(keycloakPort).
				WithStartupTimeout(2*time.Minute),
		),
	)
	kc := &Keycloak{container: container}
	if err != nil {
		return nil, errors.Join(fmt.Errorf("failed to start Keycloak: %w", err), kc.stop())
	}

	kc.URL, err = container.PortEndpoint(parent, keycloakPort, "http")
	if err != nil {
		return nil, errors.Join(fmt.Errorf("failed to get Keycloak URL: %w", err), kc.stop())
	}

	issuerURL := kc.URL + waypointRealmPath
	provider, err := authn.DiscoverOIDCProviderContext(parent, issuerURL)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("discover Keycloak: %w", err), kc.stop())
	}
	keysCtx, cancelKeys := context.WithCancel(context.Background())
	kc.cancelKeys = cancelKeys

	// Enforce startup deadline.
	stopCancelKeys := context.AfterFunc(parent, cancelKeys)
	defer stopCancelKeys()

	keys, err := keyfunc.NewDefaultCtx(
		keysCtx,
		[]string{provider.JwksURI},
	)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create Keycloak key resolver: %w", err), kc.stop())
	}
	kc.JWTConfig = authn.JWTConfig{
		Issuer:   issuerURL,
		Audience: waypointAudience,
		KeyFunc:  keys.Keyfunc,
	}
	return kc, nil
}

// AccessToken logs a fixture user into the test-only direct grant client.
func (kc *Keycloak) AccessToken(
	ctx context.Context,
	username,
	password string,
) (accessToken string, accessTokenErr error) {
	form := url.Values{
		"grant_type": {"password"},
		"client_id":  {"waypoint-tests"},
		"username":   {username},
		"password":   {password},
	}
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		kc.JWTConfig.Issuer+"/protocol/openid-connect/token",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return "", fmt.Errorf("create token request: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("request Keycloak token: %w", err)
	}

	defer func() {
		if err := response.Body.Close(); err != nil {
			accessTokenErr = errors.Join(
				err,
				accessTokenErr,
			)
		}
	}()

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Keycloak token request returned %s", response.Status)
	}

	var result struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode Keycloak token: %w", err)
	}
	if result.AccessToken == "" {
		return "", fmt.Errorf("Keycloak returned an empty access token")
	}

	return result.AccessToken, nil
}

func (kc *Keycloak) stop() error {
	if kc.cancelKeys != nil {
		kc.cancelKeys()
	}
	if kc.container == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := kc.container.Terminate(ctx); err != nil {
		return fmt.Errorf("terminate Keycloak container: %w", err)
	}
	return nil
}
