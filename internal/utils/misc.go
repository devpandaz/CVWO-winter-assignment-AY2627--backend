package utils

import (
	"os"
)

func GetIsProd() bool {
	return os.Getenv("PROD") == "true"
}
