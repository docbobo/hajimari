package models

type App struct {
	Name        string      `json:"name"`
	Icon        string      `json:"icon"`
	URL         string      `json:"url"`
	Info        string      `json:"info"`
	TargetBlank bool        `json:"targetBlank"`
	Replicas    ReplicaInfo `json:"replicas"`
	// Audience is the set of groups allowed to see the app. Empty means
	// public. Not exposed in API responses.
	Audience []string `json:"-"`
}
