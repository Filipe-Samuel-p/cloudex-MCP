package database

import (
	"log"

	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func ConnectDB() (*sqlx.DB, error) {

	dbUrl := config.GetDBUrl()

	if dbUrl == "" {
		log.Fatalf("Error on Database URL. URL Empty")
	}

	db, err := sqlx.Connect("postgres", dbUrl)
	if err != nil {
		log.Fatal("Error connecting to database: ", err)
	}

	if err := createTables(db); err != nil {
		log.Fatal("Error on create database tables: ", err)
	}

	log.Println("Tables Created")
	log.Println("Connected to database successfully")

	return db, nil
}

func createTables(db *sqlx.DB) error {
	schema := `
        DO $$ BEGIN
            CREATE TYPE user_role AS ENUM ('VIEWER', 'ADMIN');
        EXCEPTION WHEN duplicate_object THEN NULL;
        END $$;

        DO $$ BEGIN
            CREATE TYPE cloud_provider AS ENUM ('aws', 'gcp', 'azure');
        EXCEPTION WHEN duplicate_object THEN NULL;
        END $$;

        DO $$ BEGIN
            CREATE TYPE deployment_environment AS ENUM ('dev', 'staging', 'production');
        EXCEPTION WHEN duplicate_object THEN NULL;
        END $$;

        CREATE TABLE IF NOT EXISTS tb_user (
            id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
            name          TEXT        NOT NULL UNIQUE,
            email         TEXT        NOT NULL UNIQUE,
            password_hash TEXT        NOT NULL,
            role          user_role   NOT NULL DEFAULT 'VIEWER',
            created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
        );

        CREATE TABLE IF NOT EXISTS tb_cloud_account (
            id          UUID           PRIMARY KEY DEFAULT gen_random_uuid(),
            provider    cloud_provider NOT NULL,
            name        TEXT           NOT NULL,
            external_id TEXT           NOT NULL,
            created_by  UUID           REFERENCES tb_user(id) ON DELETE SET NULL,
            created_at  TIMESTAMPTZ    NOT NULL DEFAULT now(),
            UNIQUE (provider, external_id)
        );

        CREATE TABLE IF NOT EXISTS tb_cluster (
            id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
            account_id  UUID        NOT NULL REFERENCES tb_cloud_account(id) ON DELETE RESTRICT,
            name        TEXT        NOT NULL,
            region      TEXT        NOT NULL,
            k8s_version TEXT,
            created_by  UUID        REFERENCES tb_user(id) ON DELETE SET NULL,
            created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
            UNIQUE (account_id, name)
        );

        CREATE TABLE IF NOT EXISTS tb_deployment (
            id          UUID                   PRIMARY KEY DEFAULT gen_random_uuid(),
            cluster_id  UUID                   NOT NULL REFERENCES tb_cluster(id) ON DELETE RESTRICT,
            name        TEXT                   NOT NULL,
            image       TEXT                   NOT NULL,
            environment deployment_environment NOT NULL DEFAULT 'dev',
            replicas    INT                    NOT NULL DEFAULT 1 CHECK (replicas >= 0),
            created_by  UUID                   REFERENCES tb_user(id) ON DELETE SET NULL,
            created_at  TIMESTAMPTZ            NOT NULL DEFAULT now(),
            updated_at  TIMESTAMPTZ            NOT NULL DEFAULT now(),
            UNIQUE (cluster_id, name)
        );

        CREATE INDEX IF NOT EXISTS idx_deployments_environment ON tb_deployment(environment);
        CREATE INDEX IF NOT EXISTS idx_cloud_accounts_created_by ON tb_cloud_account(created_by);
        CREATE INDEX IF NOT EXISTS idx_clusters_created_by ON tb_cluster(created_by);
        CREATE INDEX IF NOT EXISTS idx_deployments_created_by ON tb_deployment(created_by);
    `
	_, err := db.Exec(schema)
	return err
}
