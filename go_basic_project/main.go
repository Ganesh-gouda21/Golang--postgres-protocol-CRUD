package main

import (
	"log"
	"pgperf/config"
	"pgperf/db"
	"pgperf/operations"
	"sync"
	"time"
)

func main() {
	queries, err := config.LoadQueries("queries.csv")
	if err != nil {
		log.Fatalf("Failed to load queries: %v", err)
	}
	operations.SetQueries(queries)

	database, err := db.Connect()
	if err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}
	defer database.Close()

	if err := db.CreateTestTable(database); err != nil {
		log.Fatalf("Failed to create test tables: %v", err)
	}

	var wg sync.WaitGroup
	start := time.Now()

	// Half workers for insertion
	for i := 0; i < config.Concurrency/4; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			operations.RunInsertionWorker(database, workerID, config.OpsPerWorker)
		}(i)
	}

	// Quarter workers for reads
	for i := config.Concurrency / 4; i < config.Concurrency/2; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			operations.RunReadWorker(database, workerID, config.OpsPerWorker)
		}(i)
	}

	// Quarter workers for updates
	for i := config.Concurrency / 2; i < 3*config.Concurrency/4; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			operations.RunUpdateWorker(database, workerID, config.OpsPerWorker)
		}(i)
	}

	// Quarter workers for deletes
	for i := 3 * config.Concurrency / 4; i < config.Concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			operations.RunDeleteWorker(database, workerID, config.OpsPerWorker)
		}(i)
	}

	wg.Wait()
	elapsed := time.Since(start)
	log.Printf("All workers completed in %s\n", elapsed)
}
