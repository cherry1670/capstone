package migration

import (
	"fmt"

	"capstone/src/graph/model"

	"gorm.io/gorm"
)

func Migrate(database *gorm.DB) error {

	if err := database.AutoMigrate(&model.User{}); err != nil {
		return fmt.Errorf("Error migrating database: %v", err)
	}

	if err := database.AutoMigrate(&model.Post{}); err != nil {
		return fmt.Errorf("Error migrating database: %v", err)
	}

	if err := database.AutoMigrate(&model.Friendship{}); err != nil {
		return fmt.Errorf("Error migrating database: %v", err)
	}

	return nil
}
