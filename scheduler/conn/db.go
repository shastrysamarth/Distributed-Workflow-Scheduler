package conn

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strconv"

	"ai.intual.scheduler/gen"
	"ai.intual.scheduler/shared"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

var DBPool *pgxpool.Pool
var DBCtx context.Context
var Queries *gen.Queries

func InitDB() {
	DBCtx = context.Background()

	// Get database connection parameters from environment variables
	dbHost := os.Getenv("INTUAL_DB_HOST")
	dbPort := os.Getenv("INTUAL_DB_PORT")
	dbName := os.Getenv("INTUAL_DB_NAME")
	dbUser := os.Getenv("INTUAL_DB_USER")
	dbPassword := os.Getenv("INTUAL_DB_PASSWORD")

	// Verify all required env vars are set
	if dbHost == "" || dbPort == "" || dbName == "" || dbUser == "" || dbPassword == "" {
		log.Fatal().Msg("Required database environment variables not set")
	}

	// Convert port to integer
	port, err := strconv.Atoi(dbPort)
	if err != nil {
		log.Fatal().Msgf("Invalid port number: %v", err)
	}

	connParams := "sslmode=require&channel_binding=require"
	if shared.GetStage() == shared.STAGE_DEV {
		connParams = "sslmode=disable"
	}
	connString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?%s", dbUser, url.QueryEscape(dbPassword), dbHost, port, dbName, connParams)

	// Configure connection pool
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		log.Fatal().Msgf("Unable to parse connection string: %v", err)
	}

	// Establish a connection pool
	DBPool, err = pgxpool.NewWithConfig(DBCtx, config)
	if err != nil {
		log.Fatal().Msgf("failed to connect to the database %v", err)
	}

	// Initialize the Queries struct
	Queries = gen.New(DBPool)
}

func CloseDB() {
	if DBPool != nil {
		DBPool.Close()
	}
}
