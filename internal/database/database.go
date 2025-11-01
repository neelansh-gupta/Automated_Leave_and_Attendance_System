package database

import (
    "postman-task2/internal/config"
    "postman-task2/internal/models"

    "gorm.io/driver/sqlite"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func Init(cfg config.Config) (*gorm.DB, error) {
    var db *gorm.DB
    var err error
    if cfg.DBDSN != "" {
        db, err = gorm.Open(postgres.Open(cfg.DBDSN), &gorm.Config{})
    } else {
        db, err = gorm.Open(sqlite.Open(cfg.DBPath), &gorm.Config{})
    }
    if err != nil {
        return nil, err
    }
    if err := db.AutoMigrate(&models.User{}, &models.LeaveRequest{}, &models.Attendance{}, &models.Notification{}); err != nil {
        return nil, err
    }
    return db, nil
}


