package operations

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"
)

// InsertRow inserts a single row into the performance_test table.
func InsertRow(db *sql.DB, workerID, opNum int) error {
	data := fmt.Sprintf("worker-%d-op-%d-data-%d", workerID, opNum, rand.Intn(100000))
	_, err := db.Exec(Queries["insert_row"], data)
	return err
}

// BulkInsertRows inserts multiple rows in a single query.
func BulkInsertRows(db *sql.DB, workerID, batchSize int) error {
	if batchSize <= 0 {
		return nil
	}

	valueStrings := make([]string, 0, batchSize)
	valueArgs := make([]interface{}, 0, batchSize)

	for i := 0; i < batchSize; i++ {
		valueStrings = append(valueStrings, fmt.Sprintf("($%d)", i+1))
		data := fmt.Sprintf("worker-%d-bulk-%d-data-%d", workerID, i, rand.Intn(100000))
		valueArgs = append(valueArgs, data)
	}

	stmt := fmt.Sprintf(Queries["bulk_insert_rows"], strings.Join(valueStrings, ","))
	_, err := db.Exec(stmt, valueArgs...)
	return err
}

// RunInsertionWorker runs insertion operations including bulk inserts.
func RunInsertionWorker(db *sql.DB, workerID, opsPerWorker int) {
	rand.Seed(time.Now().UnixNano() + int64(workerID))

	for i := 0; i < opsPerWorker; i++ {
		if rand.Float32() < 0.2 {
			start := time.Now()
			err := BulkInsertRows(db, workerID, 10)
			elapsed := time.Since(start)
			if err != nil {
				log.Printf("[Worker %d] Bulk insert error: %v", workerID, err)
			} else {
				log.Printf("[Worker %d] Bulk insert of 10 rows took %s", workerID, elapsed)
			}
			continue
		}

		start := time.Now()
		err := InsertRow(db, workerID, i)
		elapsed := time.Since(start)

		if err != nil {
			log.Printf("[Worker %d] Insert op %d error: %v", workerID, i, err)
		} else {
			log.Printf("[Worker %d] Insert op %d took %s", workerID, i, elapsed)
		}
	}
}
