// Number 12 - Admin process should be placed in separate file outside main
package migrate 

import (
	"log"
	"twelvefactor-go/internals/config"
	"twelvefactor-go/internals/database"
	"twelvefactor-go/internals/models"	
)


func main() {
	cfg := config.Load()
	db := database.Connect(cfg.DatabasePath)


	err := db.AutoMigrate(&models.User{}) 
	if err != nil {
		log.Fatal("migration failed", err)
	}
	log.Println("database migration complete")
}