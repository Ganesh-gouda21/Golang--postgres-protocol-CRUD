package operations

import (
	"database/sql"
	"log"
	"math/rand"
	"time"
)

// DeleteRow deletes a single random row.
func DeleteRow(db *sql.DB) error {
	var id int
	err := db.QueryRow(Queries["simple_lookup"]).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}

	_, err = db.Exec(Queries["delete_row"], id)
	return err
}

// CascadeDelete deletes a row that cascades to related tables.
func CascadeDelete(db *sql.DB) error {
	var id int
	err := db.QueryRow(Queries["simple_lookup"]).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}

	_, err = db.Exec(Queries["delete_row"], id)
	return err
}

// TruncateTables truncates the performance_test table and cascades.
func TruncateTables(db *sql.DB) error {
	_, err := db.Exec(Queries["truncate_tables"])
	return err
}

// RunDeleteWorker runs a mix of delete operations.
func RunDeleteWorker(db *sql.DB, workerID, opsPerWorker int) {
	rand.Seed(time.Now().UnixNano() + int64(workerID))

	for i := 0; i < opsPerWorker; i++ {
		opType := rand.Intn(3) // 0=DeleteRow,1=CascadeDelete,2=Truncate (rare)

		start := time.Now()
		var err error
		switch opType {
		case 0:
			err = DeleteRow(db)
		case 1:
			err = CascadeDelete(db)
		case 2:
			if rand.Float32() < 0.01 {
				err = TruncateTables(db)
			}
		}
		elapsed := time.Since(start)

		if err != nil {
			log.Printf("[Worker %d] Delete op error: %v", workerID, err)
		} else {
			log.Printf("[Worker %d] Delete op took %s", workerID, elapsed)
		}
	}
}
