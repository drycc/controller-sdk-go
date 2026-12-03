package api

// AuthTokenResponse is the definition of /v2/auth/login/.
type AuthTokenResponse struct {
	Token    string `json:"token"`
	Username string `json:"username,omitempty"`
}
