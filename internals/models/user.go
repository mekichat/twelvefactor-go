package models

type User struct {
	ID       uint `gorm:"primaryKey"`
	Name     string
	Email    string
	LastName string // newly addes using migrate by admin using db.AutoMigrate(&models.User{}) and we nned to run go run migrate.go everytime we add new user fields
}