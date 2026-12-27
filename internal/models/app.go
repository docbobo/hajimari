package models

type App struct {
	Name        string      `json:"name"`
	Icon        string      `json:"icon"`
	URL         string      `json:"url"`
	Info        string      `json:"info"`
	TargetBlank bool        `json:"targetBlank"`
	Replicas    ReplicaInfo `json:"replicas"`
	// Groups is the app's Audience: the groups allowed to see it. Empty means
	// public. Not exposed in API responses.
	Groups []string `json:"-"`
}
