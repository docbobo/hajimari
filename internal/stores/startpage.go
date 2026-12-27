package stores

import (
	"github.com/toboshii/hajimari/internal/models"
)

type StartpageStore interface {
	NewStartpage(startpage *models.Startpage) (string, error)
	GetStartpage(id string) (*models.Startpage, error)
	UpdateStartpage(id string, startpage *models.Startpage) (*models.Startpage, error)
	RemoveStartpage(id string) (*models.Startpage, error)
	// GetUserStartpage returns the ID of the startpage mapped to the given
	// username, or an error if no mapping exists.
	GetUserStartpage(username string) (string, error)
	// SetUserStartpage records a mapping from username to startpage ID.
	SetUserStartpage(username string, id string) error
}
