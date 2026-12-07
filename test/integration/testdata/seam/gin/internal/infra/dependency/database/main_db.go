package database

import (
	"context"
	"sync"

	"github.com/uptrace/opentelemetry-go-extra/otelgorm"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/acme/orders/internal/infra/dependency/lifecycle"
	"github.com/acme/orders/internal/infra/properties"
)

var mainDbOnce sync.Once
var mainDbInstance *gorm.DB

func GetMainDb() *gorm.DB {
	if mainDbInstance == nil {
		mainDbOnce.Do(func() {
			config := properties.Properties().MainDb
			dsn := "host=" + config.Host + " port=" + config.Port + " user=" + config.User + " password=" + config.Password + " dbname=" + config.Name
			if config.Params != "" {
				dsn += " " + config.Params
			}
			dialector := postgres.New(postgres.Config{DSN: dsn, PreferSimpleProtocol: true})
			db, err := gorm.Open(dialector, &gorm.Config{PrepareStmt: true, SkipDefaultTransaction: true})
			if err != nil {
				panic("failed to open the platform database: " + err.Error())
			}
			if err := db.Use(otelgorm.NewPlugin(otelgorm.WithoutMetrics(), otelgorm.WithoutQueryVariables())); err != nil {
				panic("failed to instrument the platform database: " + err.Error())
			}
			sqlDb, err := db.DB()
			if err != nil {
				panic("failed to configure the platform database pool: " + err.Error())
			}
			sqlDb.SetMaxOpenConns(4)
			sqlDb.SetMaxIdleConns(2)
			lifecycle.GetRegistry().Register("main database", func(context.Context) error {
				return sqlDb.Close()
			})
			mainDbInstance = db
		})
	}
	return mainDbInstance
}

func SetMainDb(db *gorm.DB) {
	mainDbOnce.Do(func() {})
	mainDbInstance = db
}
