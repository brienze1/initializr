package renderer

import (
	"strings"

	"github.com/brienze1/initializr/internal/domain/entity"
)

const (
	primaryMigrationsDir = "migrations"
	schemaOption         = "db-schema"
	schemaOwned          = "owned"
	sqlFamily            = "sql"
	dynamoDbBlock        = "dynamodb"
)

type databaseContext struct {
	Kind              string
	Family            string
	Name              string
	Title             string
	Env               string
	MigrationsDir     string
	MigrationsPackage string
	Owned             bool
	Primary           bool
}

func newDatabaseContexts(instances []entity.BlockInstance) []databaseContext {
	databases := make([]databaseContext, 0, len(instances))
	for index, instance := range instances {
		database := databaseContext{
			Kind:              instance.Block,
			Family:            instance.Family,
			Name:              instance.Name,
			Title:             strings.ToUpper(instance.Name[:1]) + instance.Name[1:],
			Env:               strings.ToUpper(instance.Name) + "_DB",
			Owned:             instance.Options[schemaOption] == schemaOwned,
			Primary:           index == 0,
			MigrationsDir:     primaryMigrationsDir,
			MigrationsPackage: primaryMigrationsDir,
		}
		if database.Kind == dynamoDbBlock {
			database.Env = strings.ToUpper(instance.Name) + "_DYNAMODB"
		}
		if !database.Primary {
			database.MigrationsDir = primaryMigrationsDir + "/" + instance.Name
			database.MigrationsPackage = instance.Name
		}
		databases = append(databases, database)
	}
	return databases
}

func (d databaseContext) expand(path string) string {
	path = strings.ReplaceAll(path, "__dbmigrations__", d.MigrationsDir)
	path = strings.ReplaceAll(path, "__dynamodb__", d.Name)
	return strings.ReplaceAll(path, "__db__", d.Name)
}
