package config

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPServer struct {
	Addr string `yaml:"address"`
}

// env-default: "production"
type Config struct {
	Env         string `yaml:"env" env:"ENV" env-required:"true"`
	StoragePath string `yaml:"storage_path" env-required:"true"`
	HTTPServer  `yaml:"http_server"`
}

func MustLoad() *Config {
	var configPath string

	configPath = os.Getenv("CONFIG_PATH")

	if configPath == "" {
		flags := flag.String("config", "", "path to the configuration file")
		flag.Parse()

		configPath = *flags

		if configPath == "" {
			log.Fatal("Config path is not set")
		}
	}
	// If path doesn't exist as given, try searching upward in parent directories
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		found := false
		// try up to 4 parent directories (project may be run from cmd/ folder)
		for i := 1; i <= 4; i++ {
			try := filepath.Join(strings.Repeat(".."+string(filepath.Separator), i), configPath)
			if _, err := os.Stat(try); err == nil {
				configPath = try
				found = true
				break
			}
		}
		if !found {
			log.Fatalf("config file does not exist: %s", configPath)
		}
	}
	var cfg Config
	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatalf("can not read config file: %s", err.Error())
	}

	return &cfg

}
