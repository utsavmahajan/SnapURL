
package db

import (
	"context"
	"log"
	"os"
	"sync"

	"github.com/go-redis/redis/v8"
)

var (
	client *redis.Client
	once   sync.Once
)

func GetRedisClient() *redis.Client {
	once.Do(func() {
		opt, err := redis.ParseURL(os.Getenv("REDIS_URL"))
		if err != nil {
			log.Printf("Invalid Redis URL: %v", err)
		}
		client = redis.NewClient(opt)
		ping, err := client.Ping(context.Background()).Result()
		if err != nil {
			log.Printf("Unable to connect to Redis: %s", err.Error())
		}
		log.Printf("Connected to Redis: %s", ping)
	})

	return client
}


