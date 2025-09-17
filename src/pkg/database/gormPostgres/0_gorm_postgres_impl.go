package gormPostgres

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Bluebirdsconsult/nerd-base-be/src/pkg/config"
	"github.com/Bluebirdsconsult/nerd-base-be/src/pkg/constant"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Interfaces for dependency injection (for testing)
type DatabaseOpener interface {
	Open(dialector gorm.Dialector, config *gorm.Config) (*gorm.DB, error)
}

type DatabasePinger interface {
	PingContext(ctx context.Context) error
}

type Logger interface {
	Fatalln(v ...interface{})
	Println(v ...interface{})
}

// Default implementations
type DefaultDatabaseOpener struct{}

func (d *DefaultDatabaseOpener) Open(dialector gorm.Dialector, config *gorm.Config) (*gorm.DB, error) {
	return gorm.Open(dialector, config)
}

type DefaultLogger struct{}

func (l *DefaultLogger) Fatalln(v ...interface{}) {
	log.Fatalln(v...)
}

func (l *DefaultLogger) Println(v ...interface{}) {
	fmt.Println(v...)
}

// Dependencies struct for injection
type DatabaseDependencies struct {
	Opener DatabaseOpener
	Logger Logger
}

// Default dependencies
var defaultDeps = &DatabaseDependencies{
	Opener: &DefaultDatabaseOpener{},
	Logger: &DefaultLogger{},
}

type gormPostgresDatabase struct {
	Db *gorm.DB
}

var (
	once       sync.Once
	dbInstance *gormPostgresDatabase
)

// Original function (backward compatibility)
func NewGormPostgresDatabase(pctx context.Context, conf *config.Config) *gormPostgresDatabase {
	return NewGormPostgresDatabaseWithDeps(pctx, conf, defaultDeps)
}

// New function with dependency injection for testing
func NewGormPostgresDatabaseWithDeps(pctx context.Context, conf *config.Config, deps *DatabaseDependencies) *gormPostgresDatabase {
	once.Do(func() {
		ctx, cancel := context.WithTimeout(pctx, 20*time.Second)
		defer cancel()

		dsn := CreateDSN(conf)

		db, err := deps.Opener.Open(postgres.Open(dsn), &gorm.Config{
			// Logger: logger.New(
			// 	log.New(os.Stdout, "\r\n", log.LstdFlags),
			// 	logger.Config{
			// 		SlowThreshold:             time.Second,
			// 		LogLevel:                  logger.Info,
			// 		IgnoreRecordNotFoundError: true,
			// 		Colorful:                  true,
			// 	},
			// ),
		})
		if err != nil {
			deps.Logger.Fatalln(constant.Red+"Gorm Postgres database connection failed"+constant.Reset, err)
			return
		}

		postgresDB, err := db.DB()
		if err != nil {
			deps.Logger.Fatalln(constant.Red+"Gorm Postgres database get sqlDB instance failed"+constant.Reset, err)
			return
		}

		postgresDB.SetMaxOpenConns(30)
		postgresDB.SetMaxIdleConns(10)
		postgresDB.SetConnMaxLifetime(1 * time.Hour)

		if err := postgresDB.PingContext(ctx); err != nil {
			deps.Logger.Fatalln(constant.Red+"Gorm Postgres database ping failed"+constant.Reset, err)
			return
		}

		dbInstance = &gormPostgresDatabase{Db: db}
		deps.Logger.Println(constant.Green + "Postgres database connection successful" + constant.Reset)
	})

	return dbInstance
}

// Exported function for DSN creation (for testing)
func CreateDSN(conf *config.Config) string {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		conf.Db.DbHost,
		conf.Db.DbPort,
		conf.Db.DbUser,
		conf.Db.DbSecret,
		conf.Db.DbName,
		conf.Db.SSLMode,
	)

	if conf.Db.SSLMode != "disable" {
		dsn += fmt.Sprintf(
			" sslrootcert=%s sslkey=%s sslcert=%s",
			conf.Db.SSLRootCertPath,
			conf.Db.SSLKeyPath,
			conf.Db.SSLCertPath,
		)
	}

	return dsn
}

func (p *gormPostgresDatabase) GetDb() *gorm.DB {
	return dbInstance.Db
}

func (p *gormPostgresDatabase) Close() error {
	postgresDB, err := p.Db.DB()
	if err != nil {
		return err
	}
	return postgresDB.Close()
}

// Helper function to reset singleton for testing
func ResetDatabaseInstance() {
	once = sync.Once{}
	dbInstance = nil
}
