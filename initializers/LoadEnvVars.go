package initializers

import (
	"fmt"
	"github.com/joho/godotenv"
)

func LoadEnvVars() {
	err := godotenv.Load()