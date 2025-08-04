package database 

import (
	"fmt"
	"log"
	"Spotify/internal/models"
	"Spotify/pkg/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)
type Database struct{
	DB *gorm.DB
}

//New database Creates a new database connection
func NewDatabase(cfg *config.Config) (*Database, error){
	dsn:= fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)
	// Set GORM logger to silent to avoid printing SQL queries
	gormConfig := &gorm.Config{
		Logger : logger.Default.LogMode(logger.Info),
	}


	db,err := gorm.Open(postgres.Open(dsn), gormConfig)

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	//Configure connection pool
	sqlDB, err := db.DB()
	if err !=nil {
		return nil, fmt.Errorf("failed to get database sqlDB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.Database.ConnMaxLifetime)

	database := &Database{DB: db}
	//Automatically migrate the models

	if err := database.AutoMigrate(); err != nil{
		return nil, fmt.Errorf("failed to auto migrate models: %w", err)
	}
	log.Println("Database connected and migrated successfully")
	return database,nil
}

//Automatically migrate the models
func (d *Database) AutoMigrate() error{
	return d.DB.AutoMigrate(
		&models.User{},
		//todo: Add other models here
		)
}

func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func (d *Database) GetDB() *gorm.DB {
	return d.DB
}
