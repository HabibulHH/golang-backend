package main

import (
	"backend/internal/db"
	"backend/internal/models"
	"log"
)

func main() {
	cfg := mustLoadConfig()

	pgPool, err := db.PostgresPool(cfg.PGURL)
	if err != nil {
		log.Fatalln(err)
	}

	app := application{
		config: cfg,
		models: models.NewModel(pgPool),
		db:     pgPool,
	}

	r := app.registerRoutes()

	log.Fatal(app.run(r))
}

// go run ./cmd/app/ --config=config/config.env

// psql -U postgres -p 5432
// DROP DATABASE gosocial;
// CREATE DATABASE gosocial;

// services:
//   app:
//     build:
//       context: ./authentication-service
//     restart: always
//     ports:
//       - "8081:8080"
//     environment:
//       DSN: "host=postgres port=5432 user=postgres password=password dbname=gosocial
//       sslmode=disable connect_timeout=5"
//     depends_on:
//       - postgres

//   postgres:
//     image: postgres:18.3
//     restart: always
//     environment:
//       POSTGRES_USER: postgres
//       POSTGRES_PASSWORD: password
//       POSTGRES_DB: gosocial
//     ports:
//       - "5432:5432"
//     volumes:
//       - postgres_data:/var/lib/postgresql

// volumes:
//   postgres_data:
