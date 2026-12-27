package models

// User is the authenticated user of a request, as vouched for by the
// authenticating reverse proxy via trusted identity headers.
type User struct {
	Username    string   `json:"username"`
	DisplayName string   `json:"displayName"`
	Email       string   `json:"email"`
	Groups      []string `json:"groups"`
}
