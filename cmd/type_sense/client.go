package type_sense

import (
	"context"
	"time"

	"github.com/typesense/typesense-go/v3/typesense"
	"github.com/typesense/typesense-go/v3/typesense/api"
)

type TypeSenseClient struct {
	client *typesense.Client
}

func New(apiKey string, server_url string) TypeSenseClient {
	return TypeSenseClient{
		client: typesense.NewClient(
			typesense.WithServer(server_url),
			typesense.WithAPIKey(apiKey),
			typesense.WithHealthcheckInterval(2*time.Minute))}
}

func (t *TypeSenseClient) Upsert(collection string, document any) error {
	t.client.Collection(collection).Documents().Upsert(context.Background(), document, nil)
	return nil
}

func (t *TypeSenseClient) IndexAccounts() error {
	schema := api.CollectionSchema{
		DefaultSortingField: new(string),
		EnableNestedFields:  new(bool),
		Fields: []api.Field{
			{
				Name: "id",
				Type: "string",
			},
			{
				Name: "name",
				Type: "string",
			},
			{
				Name: "currency",
				Type: "string",
			},
		},
		Name: "Accounts",
	}

	_, err := t.client.Collections().Create(context.Background(), &schema)

	if err != nil {
		return err
	}

	return nil
}

func (t *TypeSenseClient) IndexTransactions() error {
	schema := api.CollectionSchema{
		DefaultSortingField: new(string),
		EnableNestedFields:  new(bool),
		Fields: []api.Field{
			{
				Name: "reference_id",
				Type: "string",
			},
			{
				Name: "account_id",
				Type: "string",
			},
		},
		Name: "Transactions",
	}

	_, err := t.client.Collections().Create(context.Background(), &schema)

	if err != nil {
		return err
	}

	return nil
}
