package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// DiscoveryHandler handles the OIDC Discovery endpoint
// Endpoint: GET /.well-known/openid-configuration
// This endpoint returns the OIDC Provider Configuration Information
// which describes the provider's capabilities and endpoints.
//
// TODO: Implement the following:
// - Return DiscoveryResponse with all required OIDC discovery fields
// - Include issuer, authorization_endpoint, token_endpoint, etc.
// - Refer to: https://openid.net/specs/openid-connect-discovery-1_0.html#ProviderMetadata
func DiscoveryHandler(c echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{
		"message": "Discovery endpoint - To be implemented",
	})
}

// JWKSHandler handles the JSON Web Key Set endpoint
// Endpoint: GET /.well-known/jwks.json
// This endpoint returns the public keys used to verify JWT signatures.
//
// TODO: Implement the following:
// - Load public key(s) from configuration
// - Convert to JWK format using lestrrat-go/jwx
// - Return JWKS (JSON Web Key Set) response
// - Support key rotation in the future
func JWKSHandler(c echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{
		"message": "JWKS endpoint - To be implemented",
	})
}

// AuthorizeHandler handles the OAuth 2.0 / OIDC authorization endpoint
// Endpoint: GET /oauth/authorize
// This is the first step in the OAuth 2.0 / OIDC flow.
// Clients redirect users here to request authorization.
//
// TODO: Implement the following:
// - Parse and validate authorization request parameters
// - Validate client_id and redirect_uri
// - Handle different response_types (code, token, id_token, etc.)
// - Validate scope and prompt parameters
// - Handle PKCE parameters (code_challenge, code_challenge_method)
// - Authenticate the user (show login page if not authenticated)
// - Get user consent (if needed)
// - Generate authorization code or tokens based on response_type
// - Redirect back to client with code or tokens
func AuthorizeHandler(c echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{
		"message": "Authorization endpoint - To be implemented",
	})
}

// TokenHandler handles the OAuth 2.0 / OIDC token endpoint
// Endpoint: POST /oauth/token
// This endpoint exchanges an authorization code for tokens,
// or refreshes an access token using a refresh token.
//
// TODO: Implement the following:
// - Parse token request (grant_type, code, redirect_uri, etc.)
// - Validate client credentials (client_id, client_secret)
// - Handle different grant types:
//   - authorization_code: exchange code for tokens
//   - refresh_token: refresh access token
// - Validate PKCE code_verifier (if used)
// - Generate access_token, id_token, and optionally refresh_token
// - Sign id_token with private key
// - Return TokenResponse
func TokenHandler(c echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{
		"message": "Token endpoint - To be implemented",
	})
}

// UserInfoHandler handles the OIDC UserInfo endpoint
// Endpoint: GET /oauth/userinfo
// This endpoint returns claims about the authenticated user.
//
// TODO: Implement the following:
// - Extract and validate access_token from Authorization header
// - Verify token signature and expiration
// - Extract user ID (sub) from token
// - Retrieve user information from storage
// - Return UserInfo response with requested scopes
// - Handle scope-based claim filtering (profile, email, etc.)
func UserInfoHandler(c echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{
		"message": "UserInfo endpoint - To be implemented",
	})
}
