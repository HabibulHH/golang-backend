package main

import (
	"flag"
	"log"
	"net"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

// go run ./cmd/app/ --config=config/config.env

type config struct {
	Addr   string `env:"ADDR" env-default:":8090"`
	PGURL  string `env:"PG_URL"`
	JWTKey string `env:"JWT_KEY"`
}

func (cfg *config) validate() {
	_, err := net.ResolveTCPAddr("tcp", cfg.Addr)
	if err != nil {
		log.Fatalf("invalid ADDR: %v \n", err)
	}

	if cfg.PGURL == "" {
		log.Fatalln("PG_URL is required but not set")
	}

	if cfg.JWTKey == "" {
		log.Fatal("JWT_KEY is required but not set")
	}
}

func mustLoadConfig() *config {
	var cfg config
	var envPath string

	flag.StringVar(&envPath, "config", "", "path to config file")
	flag.Parse()

	if envPath == "" {
		envPath = os.Getenv("CONFIG_PATH")
	}

	if envPath == "" {
		envPath = "config/config.env"
	}

	err := cleanenv.ReadConfig(envPath, &cfg)
	if err != nil {
		log.Fatalf("cannot read config file (%s): %v", envPath, err)
	}

	cfg.validate()

	log.Printf("config loaded from: %s", envPath)

	return &cfg
}
