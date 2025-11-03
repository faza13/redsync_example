package main

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"sync"
	"time"

	"github.com/go-redsync/redsync/v4"
)

var quota = 100

func main() {
	ctx := context.Background()

	// Redsync example: distributed mutex
	runtime.GOMAXPROCS(4)

	var wg sync.WaitGroup
	numGoroutines := 50
	//rdb := redisConnection()
	//pool := goredis.NewPool(rdb)
	//rs := redsync.New(pool)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Simulate some work or delay to increase the chance of interleaving
			time.Sleep(time.Microsecond * time.Duration(i%5))

			// This operation is not atomic and can lead to a race condition
			substractStock(ctx, i, 1)

			//substractStockWithLock(ctx, rs, 1)
		}()
	}

	wg.Wait()
	fmt.Println("last quota", quota)
}

func substractStockWithLock(ctx context.Context, rs *redsync.Redsync, subtractStock int) {
	mutex := rs.NewMutex(
		"example_redis_lock:mutex",
		redsync.WithExpiry(8*time.Second),
	)

	if err := mutex.LockContext(ctx); err != nil {
		log.Fatalf("Failed to acquire lock: %v", err)
	}

	quota -= subtractStock

	if ok, err := mutex.UnlockContext(ctx); !ok || err != nil {
		log.Printf("Failed to release lock (ok=%v): %v", ok, err)
	}

	fmt.Println(quota)
}

func substractStock(_ context.Context, prosess int, subtractStock int) {
	quota -= subtractStock
	time.Sleep(time.Microsecond * time.Duration(prosess%5))
	//fmt.Println("process: ", prosess, " stock: ", quota, "")
}
