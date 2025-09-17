package gormPostgres

import "gorm.io/gorm"

type Database interface {
	GetDb() *gorm.DB
	Close() error
}
