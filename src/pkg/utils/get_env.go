package utils

import "os"

func GetEnv(env, defaultValue string) string {
	result := os.Getenv(env)
	if result == "" {
		return defaultValue
	}
	return result
}
