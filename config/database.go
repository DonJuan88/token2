package config

import (
	"context"
	"fmt"
	"log"

	"github.com/DonJuan88/token2/ent"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/lib/pq"
)

func ConnectDB() *ent.Client {
	// Build PostgreSQL connection string
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		ENV.DATABASE_HOST,
		ENV.DATABASE_PORT,
		ENV.DATABASE_USER,
		ENV.DATABASE_PASSWORD,
		ENV.DATABASE_NAME,
		ENV.DATABASE_SSL,
	)

	client, err := ent.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("failed opening connection to postgres: %v", err)
	}

	// Run the auto migration tool.
	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}
	return client
}
