package common

import (
	"errors"
	"os"

	log "github.com/sirupsen/logrus"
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

func GetEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
