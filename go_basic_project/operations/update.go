package operations

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"
)

// UpdateRow updates a single random row's data.
func UpdateRow(db *sql.DB) error {
	var id int
	err := db.QueryRow(Queries["simple_lookup"]).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}

	newData := fmt.Sprintf("updated-data-%d", rand.Intn(100000))
	_, err = db.Exec(Queries["update_row"], newData, id)
	return err
}

// BulkUpdateRows updates multiple rows matching a condition in a single query.
func BulkUpdateRows(db *sql.DB, batchSize int) error {
	if batchSize <= 0 {
		return nil
	}

	rows, err := db.Query("SELECT id FROM performance_test ORDER BY RANDOM() LIMIT $1", batchSize)
	if err != nil {
		return err
	}
	defer rows.Close()

	ids := make([]int, 0, batchSize)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}

	newData := fmt.Sprintf("bulk-updated-data-%d", rand.Intn(100000))
	placeholders := make([]string, len(ids))
	args := make([]interface{}, 0, len(ids)+1)
	args = append(args, newData)
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+2)
		args = append(args, id)
	}

	query := fmt.Sprintf(Queries["bulk_update_rows"], strings.Join(placeholders, ","))
	_, err = db.Exec(query, args...)
	return err
}

// RunUpdateWorker runs a mix of single and bulk updates.
func RunUpdateWorker(db *sql.DB, workerID, opsPerWorker int) {
	rand.Seed(time.Now().UnixNano() + int64(workerID))

	for i := 0; i < opsPerWorker; i++ {
		if rand.Float32() < 0.3 {
			start := time.Now()
			err := BulkUpdateRows(db, 10)
			elapsed := time.Since(start)
			if err != nil {
				log.Printf("[Worker %d] Bulk update error: %v", workerID, err)
			} else {
				log.Printf("[Worker %d] Bulk update of 10 rows took %s", workerID, elapsed)
			}
			continue
		}

		start := time.Now()
		err := UpdateRow(db)
		elapsed := time.Since(start)

		if err != nil {
			log.Printf("[Worker %d] Update op error: %v", workerID, err)
		} else {
			log.Printf("[Worker %d] Update op took %s", workerID, elapsed)
		}
	}
}
