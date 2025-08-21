package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	migrate "github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

// BuildMySQLURL constructs a golang-migrate compatible MySQL URL using viper config.
// Example: mysql://user:pass@tcp(localhost:3306)/dbname?multiStatements=true
func BuildMySQLURL(v *viper.Viper) string {
	username := v.GetString("database.username")
	password := v.GetString("database.password")
	host := v.GetString("database.host")
	port := v.GetInt("database.port")
	database := v.GetString("database.name")

	params := "multiStatements=true"

	return fmt.Sprintf("mysql://%s:%s@tcp(%s:%d)/%s?%s", username, password, host, port, database, params)
}

func BuildFileSource() (string, error) {
	abs, err := filepath.Abs("db/migrations")
	if err != nil {
		return "", err
	}

	unixPath := filepath.ToSlash(abs)

	return "file://" + unixPath, nil
}

func RunMigrations(v *viper.Viper, log *logrus.Logger) error {
	fileSrc, err := BuildFileSource()
	if err != nil {
		return fmt.Errorf("failed to resolve migrations path: %w", err)
	}

	dbURL := BuildMySQLURL(v)

	m, err := migrate.New(fileSrc, dbURL)
	if err != nil {
		return fmt.Errorf("failed to init migrator: %w", err)
	}
	defer func() {
		src, dberr := m.Close()
		if dberr != nil {
			log.WithError(dberr).Warn("migrate close db error")
		}
		if src != nil {
			// nothing else to do
		}
	}()

	start := time.Now()
	err = m.Up()
	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.WithField("duration", time.Since(start)).Info("database migrations: up-to-date")
			return nil
		}
		return fmt.Errorf("migration up error: %w", err)
	}

	log.WithField("duration", time.Since(start)).Info("database migrations applied successfully")
	return nil
}
