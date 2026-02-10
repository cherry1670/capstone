package migration

import (
	"fmt"

	"github.com/99designs/gqlgen/codegen/testserver/benchmark/generated/models"
	"gorm.io/gorm"
)

func Migrate(database *gorm.DB) error {

	if err := database.AutoMigrate(&models.User{}); err != nil {
		return fmt.Errorf("Error migrating database: %v", err)
	}

	return nil
}
