package config

import (
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env         string `yaml:"env" env-default:"local"`
	StoragePath string `yaml:"storage_path" env-required:"true"`
	HttpServer  `yaml:"http_server"`
}

type HttpServer struct {
	Address      string        `yaml:"address" env-default:"localhost:8000"`
	Timeout      time.Duration `yaml:"timeout" env-default:"4s"`
	Idle_timeout time.Duration `yaml:"idle_timeout" env-default:"10s"`
}

func LoadConfig() *Config {
	var cfg Config
	var yaml_path string = "./config/config.yaml"
	const op string = "./internal/config/config.go/LoadConfig"

	if _, err := os.Stat(yaml_path); err != nil {
		log.Fatalf("%s - %s", op, err)
	}

	if err := cleanenv.ReadConfig(yaml_path, &cfg); err != nil {
		log.Fatalf("%s - %s", op, err)
	}

	return &cfg
}
