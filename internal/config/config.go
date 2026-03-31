package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HttpServer struct {
	Addr string `yaml:"address" env-required:"true"` // Addr is the address for the HTTP server to listen on, it is required and can be set using the environment variable HTTP_SERVER_ADDR or in the config file
}

type Config struct {
	Env         string `yaml:"env" env:"ENV" env-required:"true"` // Env is the environment the application is running in, it is required and can be set using the environment variable ENV or in the config file
	StoragePath string `yaml:"storage_path" env-required:"true"`
	HttpServer  `yaml:"http_server"`
}

func MustLoad() *Config { // MustLoad is a function that loads the config file and returns a pointer to the Config struct, if there is an error, it panics

	var configpath string

	configpath = os.Getenv("CONFIG_PATH")

	if configpath == "" {
		flags := flag.String("config", "", "path to the config file") // flag is used to specify the path to the config file, it is optional and will override the environment variable if set
		flag.Parse()                                                  //mainly flag parses the command-line arguments and sets the values of the flags defined in the program. It is typically called in the main function of a Go program to process the command-line arguments before the program starts executing its main logic.

		configpath = *flags

		if configpath == "" { // if the config path is still empty, panic
			log.Fatal("config path is not set")
		}

	}

	if _, err := os.Stat(configpath); os.IsNotExist(err) { // check if the config file exists, if not panic
		log.Fatalf("config file does not exist: %s", configpath)

	}

	var cfg Config

	err := cleanenv.ReadConfig(configpath, &cfg) // read the config file and unmarshal it into the cfg struct, if there is an error, panic

	if err != nil { // if there is an error reading the config file, panic
		log.Fatalf("cannot read config: %s", err.Error())
	}

	return &cfg // return a pointer to the Config struct written with mustload, it will panic if there is an error loading the config file

}
