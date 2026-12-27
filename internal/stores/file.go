package stores

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"sync"

	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/toboshii/hajimari/internal/models"
	"gopkg.in/yaml.v3"
)

const filePath = "/data/%s.yaml"
const usersFilePath = "/data/users.yaml"

// startpageIDs are always server-generated nanoids; rejecting anything else
// keeps URL slugs out of unintended filesystem paths.
var startpageIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

var usersFileMu sync.Mutex

type fileStore struct {
	StartpageStore
}

func NewFileStore() StartpageStore {
	return &fileStore{}
}

func (s *fileStore) NewStartpage(startpage *models.Startpage) (string, error) {
	id, err := gonanoid.New()
	if err != nil {
		return "", err
	}

	startpage.ID = id

	if data, err := yaml.Marshal(&startpage); err != nil {
		return "", err
	} else if err := os.WriteFile(fmt.Sprintf(filePath, id), data, 0600); err != nil {
		return "", err
	}

	return startpage.ID, nil
}

func (s *fileStore) GetStartpage(id string) (*models.Startpage, error) {
	if !startpageIDPattern.MatchString(id) {
		return nil, fmt.Errorf("invalid startpage id %q", id)
	}
	file, err := os.ReadFile(fmt.Sprintf(filePath, id))
	if err != nil {
		return nil, fmt.Errorf("startpage %s doesn't exist", id)
	}
	startpage := models.Startpage{}

	err2 := yaml.Unmarshal(file, &startpage)
	if err2 != nil {
		return nil, err2
	}

	return &startpage, nil
}

func (s *fileStore) UpdateStartpage(id string, startpage *models.Startpage) (*models.Startpage, error) {
	if !startpageIDPattern.MatchString(id) {
		return nil, fmt.Errorf("invalid startpage id %q", id)
	}
	_, err := os.ReadFile(fmt.Sprintf(filePath, id))
	if err != nil {
		return nil, fmt.Errorf("startpage %s doesn't exist", id)
	}

	if data, err := yaml.Marshal(&startpage); err != nil {
		return nil, err
	} else if err := os.WriteFile(fmt.Sprintf(filePath, id), data, 0600); err != nil {
		return nil, err
	}

	return startpage, nil
}

func (s *fileStore) RemoveStartpage(id string) (*models.Startpage, error) {
	if !startpageIDPattern.MatchString(id) {
		return nil, fmt.Errorf("invalid startpage id %q", id)
	}
	if _, err := os.Stat(fmt.Sprintf(filePath, id)); err != nil {
		return nil, fmt.Errorf("startpage %s doesn't exist", id)
	}

	if err := os.Remove(fmt.Sprintf(filePath, id)); err != nil {
		return nil, err
	}

	return nil, nil
}

func (s *fileStore) GetUserStartpage(username string) (string, error) {
	usersFileMu.Lock()
	defer usersFileMu.Unlock()

	users, err := readUsersFile()
	if err != nil {
		return "", err
	}
	if id, ok := users[username]; ok {
		return id, nil
	}
	return "", fmt.Errorf("no startpage mapped to user %q", username)
}

func (s *fileStore) SetUserStartpage(username string, id string) error {
	usersFileMu.Lock()
	defer usersFileMu.Unlock()

	users, err := readUsersFile()
	if err != nil {
		return err
	}
	users[username] = id

	data, err := yaml.Marshal(users)
	if err != nil {
		return err
	}
	return os.WriteFile(usersFilePath, data, 0600)
}

func readUsersFile() (map[string]string, error) {
	users := map[string]string{}
	data, err := os.ReadFile(usersFilePath)
	if errors.Is(err, os.ErrNotExist) {
		return users, nil
	}
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(data, &users); err != nil {
		return nil, err
	}
	return users, nil
}
