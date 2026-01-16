package handlers

import (
	"os"
	"path/filepath"

	"github.com/krishna-kolasani/dhriti/models"
)

func Scan(path string) []models.File {
	var files []models.File
	entries, err := os.ReadDir(path)
	if err != nil {
		panic(err)
	}

	for _, entry := range entries {
		var file models.File

		file.Path = filepath.Join(path, entry.Name())
		file.IsDir = entry.IsDir()

		fileInfo, err := entry.Info()
		if err != nil {
			panic(err)
		}
		file.Size = fileInfo.Size()

		files = append(files, file)

	}
	return files
}
