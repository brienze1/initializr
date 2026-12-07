package renderer

import (
	"strings"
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

func (d databaseContext) expand(path string) string {
	path = strings.ReplaceAll(path, "__dbmigrations__", d.MigrationsDir)
	path = strings.ReplaceAll(path, "__dynamodb__", d.Name)
	return strings.ReplaceAll(path, "__db__", d.Name)
}
