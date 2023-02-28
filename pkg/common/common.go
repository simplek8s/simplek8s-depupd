package common

import (
	"errors"
	"log"
	"os"
)

func CheckIfError(err error) {
	if err == nil {
		return
	}

	log.Fatal(err)
}

func CheckFileExists(filePath string) bool {
	_, error := os.Stat(filePath)
	return !errors.Is(error, os.ErrNotExist)
}
