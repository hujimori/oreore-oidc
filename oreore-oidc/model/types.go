package model

// AuthorizationRequest represents an OAuth 2.0 / OIDC authorization request
// Used in: Authorization Endpoint (/oauth/authorize)
// TODO: Add fields like:
// - ResponseType (code, token, id_token, etc.)
// - ClientID
// - RedirectURI
// - Scope
// - State
// - Nonce (for OIDC)
// - CodeChallenge, CodeChallengeMethod (for PKCE)
type AuthorizationRequest struct {
	// Fields will be added during implementation
}

// TokenRequest represents an OAuth 2.0 / OIDC token request
// Used in: Token Endpoint (/oauth/token)
// TODO: Add fields like:
// - GrantType (authorization_code, refresh_token, etc.)
// - Code (for authorization_code grant)
// - RedirectURI
// - ClientID
// - ClientSecret
// - RefreshToken (for refresh_token grant)
// - CodeVerifier (for PKCE)
type TokenRequest struct {
	// Fields will be added during implementation
}

// TokenResponse represents an OAuth 2.0 / OIDC token response
// Used in: Token Endpoint (/oauth/token) response
// TODO: Add fields like:
// - AccessToken
// - TokenType (typically "Bearer")
// - ExpiresIn
// - RefreshToken
// - IDToken (for OIDC)
// - Scope
type TokenResponse struct {
	// Fields will be added during implementation
}

// UserInfo represents OIDC user information
// Used in: UserInfo Endpoint (/oauth/userinfo)
// TODO: Add standard OIDC claims:
// - Sub (subject identifier)
// - Name
// - Email
// - EmailVerified
// - Picture
// - etc.
type UserInfo struct {
	// Fields will be added during implementation
}

// OIDCError represents an OAuth 2.0 / OIDC error response
// Used in: All endpoints for error responses
// TODO: Add fields like:
// - Error (error code: invalid_request, invalid_client, etc.)
// - ErrorDescription
// - ErrorURI
type OIDCError struct {
	// Fields will be added during implementation
}

// DiscoveryResponse represents the OIDC Provider Configuration Information
// Used in: Discovery Endpoint (/.well-known/openid-configuration)
// TODO: Add required fields per OIDC Discovery spec:
// - Issuer
// - AuthorizationEndpoint
// - TokenEndpoint
// - UserInfoEndpoint
// - JwksURI
// - ScopesSupported
// - ResponseTypesSupported
// - GrantTypesSupported
// - SubjectTypesSupported
// - IDTokenSigningAlgValuesSupported
type DiscoveryResponse struct {
	// Fields will be added during implementation
}

// Client represents an OAuth 2.0 / OIDC client application
// Used internally for client validation and management
// TODO: Add fields like:
// - ClientID
// - ClientSecret
// - RedirectURIs (allowed redirect URIs)
// - GrantTypes (allowed grant types)
// - Scopes (allowed scopes)
type Client struct {
	// Fields will be added during implementation
}

// User represents a user in the system
// Used for authentication and providing user information
// TODO: Add fields like:
// - ID (subject)
// - Username
// - Email
// - Password (hashed)
// - Profile information
type User struct {
	// Fields will be added during implementation
}
