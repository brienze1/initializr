package renderer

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
