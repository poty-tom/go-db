package bootstrap

import (
	"go-db/internal/config"
	"go-db/internal/infrastructure/db"
)

// RunService はdb-goのサービス起動を統括する
func RunService() error {
	// load config
	config, err := config.Load()
	if err != nil {
		return err
	}

	// create db client
	_, err = db.NewDBClient(config)
	if err != nil {
		return err
	}
	// Do something with dbClient
	return nil
}
