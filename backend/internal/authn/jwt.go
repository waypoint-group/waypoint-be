// Package authn verifies identities and carries authentication context.
package authn

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims contains the registered access token claims, as well as the email claim.
type JWTClaims struct {
	jwt.RegisteredClaims
	// Email is supplied by the issuer.
	Email string `json:"email"`
}

// JWTConfig contains the trusted issuer, audience, and key resolver for
// access tokens. KeyFunc must return trusted RSA public keys; it must not
// trust keys supplied by the token.
type JWTConfig struct {
	// Issuer is the exact issuer URL accepted by the API.
	Issuer string
	// Audience is the audience required in access tokens for this API.
	Audience string
	// KeyFunc resolves the RSA public key used to verify a token's signature.
	KeyFunc jwt.Keyfunc
}

// OIDCProvider contains the issuer and endpoints read from OIDC discovery.
type OIDCProvider struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	JwksURI               string `json:"jwks_uri"`
}

// DiscoverOIDCProvider fetches and parses the OpenID Connect discovery document.
func DiscoverOIDCProvider(issuer string) (*OIDCProvider, error) {
	return DiscoverOIDCProviderContext(context.Background(), issuer)
}

// DiscoverOIDCProviderContext also observes the caller's startup deadline.
func DiscoverOIDCProviderContext(ctx context.Context, issuer string) (*OIDCProvider, error) {
	c := http.Client{
		Timeout: 10 * time.Second,
	}
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		issuer+"/.well-known/openid-configuration",
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create OIDC discovery request: %w", err)
	}
	response, err := c.Do(request)
	if err != nil {
		return nil, fmt.Errorf("request OIDC discovery: %w", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OIDC discovery returned %s", response.Status)
	}

	var provider OIDCProvider
	if err := json.NewDecoder(response.Body).Decode(&provider); err != nil {
		return nil, fmt.Errorf("decode OIDC discovery response: %w", err)
	}

	if provider.Issuer != issuer {
		return nil, fmt.Errorf(
			"issuer mismatch: got %q, want %q",
			provider.Issuer,
			issuer,
		)
	}

	return &provider, nil
}

// ValidateJWT verifies an RS256 access token's signature, issuer, audience,
// expiration, and optional not-before claim. It requires an expiration and a
// nonempty subject but does not validate the email claim. The returned claims
// are also stored in token.Claims.
func ValidateJWT(raw string, jwtConfig JWTConfig) (*jwt.Token, *JWTClaims, error) {
	claims := &JWTClaims{}
	token, err := jwt.ParseWithClaims(
		raw,
		claims,
		jwtConfig.KeyFunc,
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(jwtConfig.Issuer),
		jwt.WithAudience(jwtConfig.Audience),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("parse token: %w", err)
	}

	if claims.Subject == "" {
		return nil, nil, fmt.Errorf("token missing subject claim")
	}
	if claims.Issuer != jwtConfig.Issuer {
		return nil, nil, fmt.Errorf("token issuer claim mismatch")
	}

	return token, claims, nil
}
