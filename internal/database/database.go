package database

import (
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

const defaultDSN = "root:@tcp(localhost:3306)/golang?parseTime=true"

// Connect opens a MySQL connection using the DATABASE_DSN env var,
// falling back to a local default.
func Connect() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = defaultDSN
	}

	return gorm.Open(mysql.Open(dsn), &gorm.Config{})
}
