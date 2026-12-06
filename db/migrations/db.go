// Command db.go creates a new, empty, timestamped migration file.
//
//	go run db.go create users   # creates <unix_timestamp>_create_users.sql
//	go run db.go                # creates <unix_timestamp>.sql
package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	name := fmt.Sprintf("%d", time.Now().Unix())
	if len(os.Args) >= 2 {
		name += "_" + strings.Join(os.Args[1:], "_")
	}
	path := name + ".sql"

	// O_EXCL refuses to overwrite an existing migration.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create migration %s: %v\n", path, err)
		os.Exit(1)
	}
	if err := f.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "close migration %s: %v\n", path, err)
		os.Exit(1)
	}
	fmt.Println(path)
}
