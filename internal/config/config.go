package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HttpServer struct {
	Addr string `yaml:"address" env-required:"true"`
}

type ConfigStruct struct {
	Env         string     `yaml:"env" env:"ENV" env-required:"true" env-default:"production"`
	StoragePath string     `yaml:"storage_path" env-required:"true"`
	HttpServer  HttpServer `yaml:"http_server"`
}

// the MustLoad function return the Config pointer
func MustLoad() *ConfigStruct {
	var configPath string
	configPath = os.Getenv("CONFIG_PATH")

	println(`The Config Path location is`, configPath)

	// Check if the config path not available then get the env from the flag
	if configPath == "" {
		flags := flag.String("config", "", "path t the configuration file")
		flag.Parse()

		configPath = *flags

		if configPath == "" {
			log.Fatal("config path is required")
		}
	}

	// Check if the config path exists and check the error is isNotExist
	if info, err := os.Stat(configPath); os.IsNotExist((err)) {
		println(`Config Path Info: `, info)
		log.Fatalf("config file does not exist %s", configPath)
	}

	// Read the config
	var cfg ConfigStruct

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatalf("can not read config file: %s", err.Error())
	}

	return &cfg

}
