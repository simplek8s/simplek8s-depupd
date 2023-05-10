package common

import (
	"errors"
	"os"
	"regexp"

	log "github.com/sirupsen/logrus"
)

func IsStringInList(value string, list []string) bool {
	for _, v := range list {
		if value == v {
			return true
		}
	}
	return false
}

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

func IsCmdlineDebug() bool {
	if cmdlineContent, err := os.ReadFile("/proc/cmdline"); err != nil {
		log.Debug(err)
	} else if match, err := regexp.Match(`\s*debug\s*`, cmdlineContent); err != nil {
		log.Debug(err)
	} else if match {
		return true
	}
	return false
}
