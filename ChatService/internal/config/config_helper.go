package config

import (
	"os"
	"strconv"
	"log"
	"github.com/joho/godotenv"
)

func LoadEnvironment(){
	err := godotenv.Load("configs/local.env")
	if err  != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
}

func getEnv(key string, defVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defVal
}

func getEnvAsInt(name string, defVal int) int {
	valueStr := getEnv(name, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defVal
}