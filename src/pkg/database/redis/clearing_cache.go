package redis

import (
	"log"
)

func (r *RedisClient) ClearTodoCache() {
	keysTodo, err := r.ScanKeys("todo:*")
	if err != nil {
		log.Printf("Failed to scan keys (todo): %v", err)
	}

	keyTodos, err := r.ScanKeys("todos:*")
	if err != nil {
		log.Printf("Failed to scan keys (todos): %v", err)
	}

	allKeys := append(keysTodo, keyTodos...)

	for _, key := range allKeys {
		r.Delete(key)
	}

}
