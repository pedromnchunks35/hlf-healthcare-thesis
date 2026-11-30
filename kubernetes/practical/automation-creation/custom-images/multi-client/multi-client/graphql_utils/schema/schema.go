package schema

import (
	"multi-client/graphql_utils/objects"

	"github.com/graphql-go/graphql"
)

func CreateSchema() (graphql.Schema, error) {
	return graphql.NewSchema(
		graphql.SchemaConfig{
			Query:    objects.Query,
			Mutation: objects.Mutation,
		},
	)
}
