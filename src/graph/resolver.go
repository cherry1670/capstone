package graph

import (
	"database/sql"

	"capstone/src/config"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	Config *config.Config
	DB     *sql.DB
}
