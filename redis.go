package main

import (
	"github.com/redis/go-redis/v9"
	"time"
)

func redisConnection() *redis.Client {
	addr := "127.0.0.1:6379"
	db := 0

	// Initialize Redis client
	rdb := redis.NewClient(&redis.Options{
		Addr:         addr,
		DB:           db,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
	})

	//ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	//defer cancel()
	//
	//// Ping to verify connection
	//if err := rdb.Ping(ctx).Err(); err != nil {
	//	log.Fatalf("Failed to connect to Redis at %s: %v", addr, err)
	//}

	return rdb
}
