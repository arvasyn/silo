package administrator

import (
	"errors"
	"os"
	"strings"
)

type Admin struct {
	Name string
	Hash string
}

var (
	ErrFailedToOpenFile      = errors.New("failed to open the database")
	ErrAdministratorNotFound = errors.New("administrator not found")
)

func Get(name string) (*Admin, error) {
	dataDirectory := strings.TrimSuffix(os.Getenv("DATA_DIRECTORY"), "/") + "/"
	filePath := dataDirectory + "administrators.db"

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, ErrFailedToOpenFile
	}

	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		if parts[0] == name {
			return &Admin{
				Name: parts[0],
				Hash: parts[1],
			}, nil
		}
	}

	return nil, ErrAdministratorNotFound
}
