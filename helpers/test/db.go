package test_helper

import (
	"bitbucket.org/epicglue/api/connection/database/postgres"
	"fmt"
	"github.com/jinzhu/gorm"
	"os"
)

func TestDBConnection() *gorm.DB {
	db, err := gorm.Open("postgres", "host=localhost user=epic password=epic dbname=epic_glue_test sslmode=disable port=5433")

	if err != nil {
		panic(fmt.Sprintf("No error should happen when connecting to test database, but got err=%+v", err))
	}

	// db.SetLogger(Logger{log.New(os.Stdout, "\r\n", 0)})
	// db.SetLogger(log.New(os.Stdout, "\r\n", 0))
	if os.Getenv("DEBUG") == "true" {
		db.LogMode(true)
	}

	db.DB().SetMaxIdleConns(10)

	return db
}

func HasRecordsInTable(tableName string) bool {
	var count int

	postgres.NewPostgres().DB().QueryRow(fmt.Sprintf(`
		SELECT
			COUNT(*) AS c
		FROM
			"%s"
	`, tableName)).Scan(&count)

	return count > 0
}

func HasRecordsInTableWithCondition(tableName string, condition string) bool {
	var count int

	query := fmt.Sprintf(`
		SELECT
			COUNT(*) AS c
		FROM
			"%s"
		WHERE
			%s
	`, tableName, condition)

	postgres.NewPostgres().DB().QueryRow(query).Scan(&count)

	return count > 0
}
