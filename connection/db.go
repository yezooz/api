package connection

import (
	"bitbucket.org/epicglue/common/config"
	"database/sql"
	"fmt"
	"github.com/Sirupsen/logrus"
	_ "github.com/lib/pq"
	"regexp"
	"runtime/debug"
)

type DBConnection struct {
	db *sql.DB
}

func newDBConnection() *DBConnection {
	log.Debug("NewDB")

	conf := config.LoadConfig()

	dbinfo := fmt.Sprintf("user=%s password=%s dbname=%s port=%d sslmode=disable", conf.Db.User, conf.Db.Pass, conf.Db.Name, conf.Db.Port)
	db, err := sql.Open("postgres", dbinfo)
	db.SetMaxIdleConns(conf.Db.MaxConnections)
	db.SetMaxOpenConns(conf.Db.MaxConnections)

	if err != nil {
		log.WithFields(logrus.Fields{
			"stack": string(debug.Stack()),
		}).Error(err)

		return nil
	}

	return &DBConnection{db}
}

func (c *DBConnection) Get() *sql.DB {
	return c.db
}

func (c *DBConnection) Check() bool {
	versionExpression, _ := regexp.Compile("PostgreSQL 9.5.([0-9]+)")

	var version string
	result := c.db.QueryRow("select version()")
	result.Scan(&version)

	if !versionExpression.MatchString(version) {
		log.WithFields(logrus.Fields{
			"stack": string(debug.Stack()),
		}).Errorf("Invalid PostgreSQL version (%s)", version)

		return false
	}

	return c.db.Ping() == nil
}
