package operations

import (
	"database/sql"
	"log"
	"math/rand"
	"time"
)

// SimpleLookup selects a row by id.
func SimpleLookup(db *sql.DB) error {
	var id int
	err := db.QueryRow(Queries["simple_lookup"]).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}

	var data string
	return db.QueryRow(Queries["read_data"], id).Scan(&data)
}

// JoinQuery performs a join between performance_test and performance_test_meta.
func JoinQuery(db *sql.DB) error {
	rows, err := db.Query(Queries["join_query"])
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var data, category string
		var value int
		if err := rows.Scan(&id, &data, &category, &value); err != nil {
			return err
		}
	}
	return rows.Err()
}

// AggregationQuery performs aggregation grouped by category.
func AggregationQuery(db *sql.DB) error {
	rows, err := db.Query(Queries["aggregation_query"])
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var category string
		var count int
		var avg, max, min float64
		if err := rows.Scan(&category, &count, &avg, &max, &min); err != nil {
			return err
		}
	}
	return rows.Err()
}

// OLAPQuery performs a window function query.
func OLAPQuery(db *sql.DB) error {
	rows, err := db.Query(Queries["olap_query"])
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id, rank int
		var data string
		var value int
		if err := rows.Scan(&id, &data, &value, &rank); err != nil {
			return err
		}
	}
	return rows.Err()
}

// RunReadWorker runs a mix of read queries.
func RunReadWorker(db *sql.DB, workerID, opsPerWorker int) {
	rand.Seed(time.Now().UnixNano() + int64(workerID))

	for i := 0; i < opsPerWorker; i++ {
		opType := rand.Intn(4) // 0=SimpleLookup,1=Join,2=Aggregation,3=OLAP

		start := time.Now()
		var err error
		switch opType {
		case 0:
			err = SimpleLookup(db)
		case 1:
			err = JoinQuery(db)
		case 2:
			err = AggregationQuery(db)
		case 3:
			err = OLAPQuery(db)
		}
		elapsed := time.Since(start)

		if err != nil {
			log.Printf("[Worker %d] Read op %d error: %v", workerID, i, err)
		} else {
			log.Printf("[Worker %d] Read op %d took %s", workerID, i, elapsed)
		}
	}
}
