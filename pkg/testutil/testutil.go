package testutil

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/schema"
	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
	"github.com/pressly/goose/v3"
)

var (
	once       sync.Once
	testPool   *pgxpool.Pool
	testDB     *postgres.Postgres
	dockerPool *dockertest.Pool
	resource   *dockertest.Resource
	errSetup   error
)

// SetupTestDB initializes the test database (Docker + migrations) lazily and returns the Postgres wrapper.
func SetupTestDB() (*postgres.Postgres, error) {
	once.Do(func() {
		// Set up dockertest pool
		dockerPool, errSetup = dockertest.NewPool("")
		if errSetup != nil {
			log.Fatalf("Could not construct pool: %s", errSetup)
			return
		}

		// Ping Docker to ensure connection
		errSetup = dockerPool.Client.Ping()
		if errSetup != nil {
			log.Fatalf("Could not connect to Docker: %s", errSetup)
			return
		}

		// Run Postgres container
		// Adjust tag, env vars as needed (e.g., use "postgres:14" or specific version)
		resource, errSetup = dockerPool.RunWithOptions(&dockertest.RunOptions{
			Repository: "postgres",
			Tag:        "latest",
			Env: []string{
				"POSTGRES_PASSWORD=secret",
				"POSTGRES_USER=postgres",
				"POSTGRES_DB=postgres",
			},
			PortBindings: map[docker.Port][]docker.PortBinding{
				"5432/tcp": {{HostIP: "localhost", HostPort: "0/tcp"}}, // Let Docker assign a random port
			},
		}, func(config *docker.HostConfig) {
			// Set AutoRemove to true so that stopped container is removed automatically
			config.AutoRemove = true
			config.RestartPolicy = docker.RestartPolicy{Name: "no"}
		})
		if errSetup != nil {
			log.Fatalf("Could not start resource: %s", errSetup)
			return
		}

		// Set an expiration for the container (e.g., 10 minutes) to avoid leaks
		errSetup = resource.Expire(600)
		if errSetup != nil {
			return
		}

		// Exponential backoff-retry to connect to the database
		errSetup = dockerPool.Retry(func() error {
			var err error
			port := resource.GetPort("5432/tcp")
			dsn := fmt.Sprintf("postgres://postgres:secret@localhost:%s/postgres?sslmode=disable", port)
			config, err := pgxpool.ParseConfig(dsn)
			if err != nil {
				return err
			}
			testPool, err = pgxpool.NewWithConfig(context.Background(), config)
			if err != nil {
				return err
			}
			return testPool.Ping(context.Background())
		})
		if errSetup != nil {
			log.Fatalf("Could not connect to database: %s", errSetup)
			return
		}

		// Run migrations (only once)
		Migrate(testPool, schema.EmbedMigrations)
		testDB = &postgres.Postgres{Db: testPool}
	})

	if errSetup != nil {
		return nil, errSetup
	}
	return testDB, nil
}

// TeardownTestDB cleans up the test database resources.
func TeardownTestDB() {
	log.Println("Cleaning up test database resources...")
	if testPool != nil {
		testPool.Close()
	}
	if dockerPool != nil && resource != nil {
		if err := dockerPool.Purge(resource); err != nil {
			log.Printf("Could not purge resource: %s", err)
		}
	}
}

func Migrate(postgresPool *pgxpool.Pool, migrationBasePath fs.FS) {
	const postgresMigrationsPath = "postgres/migrations"

	goose.SetBaseFS(migrationBasePath)
	goose.SetSequential(true)
	goose.SetVerbose(true)

	pool := stdlib.OpenDBFromPool(postgresPool)

	// Set dialect to be used for migration
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}

	_, err := goose.GetDBVersion(pool)
	if err != nil {
		log.Fatalf("failed to get db version: %v", err)
	}

	// Perform migration
	if err := goose.Up(pool, postgresMigrationsPath); err != nil {
		log.Fatal(err)
	}
}
