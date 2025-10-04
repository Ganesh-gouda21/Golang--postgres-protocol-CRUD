package config

import (
	"encoding/csv"
	"os"
)

const (
	PGHost     = "localhost"
	PGPort     = 5432
	PGUser     = "postgres"
	PGPassword = "gani@2021"
	PGDBName   = "jdbc"

	Concurrency  = 8
	OpsPerWorker = 50
)

func LoadQueries(csvPath string) (map[string]string, error) {
	file, err := os.Open(csvPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	queries := make(map[string]string)
	for i, row := range records {
		if i == 0 {
			continue // skip header
		}
		if len(row) >= 2 {
			queries[row[0]] = row[1]
		}
	}
	return queries, nil
}
