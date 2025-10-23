package migrate

import (
	"database/sql"
	"github.com/golang-migrate/migrate/database/sqlite3"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("please provide a migration direction: 'up' or 'down' ")
	}

	direction := os.Args[1]

	db, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	instance, err := sqlite3.WithInstance(db, &sqlite3.Config{})
	if err != nil {
		log.Fatal(err)
	}

	fcr
}
