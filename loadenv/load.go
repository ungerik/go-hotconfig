package loadenv

import (
	"context"

	"unger.software/go-fs"
)

// LoadEnvJSON loads JSON configuration with environment variable overrides.
//
// This is a loader function compatible with hotconfig.LoadAndWatch and
// MustLoadAndWatch. It:
//  1. Unmarshals the JSON file into a configuration struct of type T
//  2. Overrides values with environment variables based on `env` struct tags
//
// Environment variables are parsed using the `env` struct tag.
// See ParseEnv for details on struct tag format and supported types.
//
// Warning: the returned value has the environment variables already applied,
// and a Loader saves exactly that value. With a save function, Loader.Set and
// Loader.Mutate write every environment override into the config file: the
// file's own value for the field is lost, the override stays after the
// environment variable is unset, and secrets passed through the environment are
// stored in plain text. Pass nil as the save function when loading with this
// function, or save through a separate Loader whose load function reads only the
// file.
//
// Type Parameters:
//   - T: The configuration type to unmarshal from JSON
//
// Example:
//
//	type Config struct {
//	    Database string `json:"database" env:"DB_NAME"`
//	    Port     int    `json:"port"     env:"APP_PORT"`
//	    Debug    bool   `json:"debug"    env:"DEBUG"`
//	}
//
//	// config.json contains: {"database": "dev.db", "port": 3000, "debug": false}
//	// Environment has: DB_NAME=prod.db, APP_PORT=8080
//
//	loader := hotconfig.MustLoadAndWatch(
//	    "config.json",
//	    loadenv.LoadEnvJSON[*Config],
//	    nil, nil, nil, nil,
//	)
//
//	config := loader.Get()
//	// Result: {Database: "prod.db", Port: 8080, Debug: false}
//	// DB_NAME and APP_PORT from environment override JSON values
//
// Example with error handling:
//
//	loader, err := hotconfig.LoadAndWatch(
//	    "config.json",
//	    loadenv.LoadEnvJSON[Config],
//	    nil, // save (keep nil with loadenv so overrides are not written back)
//	    nil,
//	    func(err error) Config {
//	        log.Printf("Config error: %v", err)
//	        return Config{Database: "fallback.db", Port: 8080}
//	    },
//	    nil,
//	)
func LoadEnvJSON[T any](file fs.File) (config T, err error) {
	err = file.ReadJSON(context.Background(), &config)
	if err != nil {
		return *new(T), err
	}
	err = ParseEnv(&config)
	if err != nil {
		return *new(T), err
	}
	return config, nil
}

// LoadEnvXML loads XML configuration with environment variable overrides.
//
// This is a loader function compatible with hotconfig.LoadAndWatch and
// MustLoadAndWatch. It:
//  1. Unmarshals the XML file into a configuration struct of type T
//  2. Overrides values with environment variables based on `env` struct tags
//
// Environment variables are parsed using the `env` struct tag.
// See ParseEnv for details on struct tag format and supported types.
//
// Warning: the returned value has the environment variables already applied,
// and a Loader saves exactly that value. With a save function, Loader.Set and
// Loader.Mutate write every environment override into the config file: the
// file's own value for the field is lost, the override stays after the
// environment variable is unset, and secrets passed through the environment are
// stored in plain text. Pass nil as the save function when loading with this
// function, or save through a separate Loader whose load function reads only the
// file.
//
// Type Parameters:
//   - T: The configuration type to unmarshal from XML
//
// Example:
//
//	type Config struct {
//	    XMLName  xml.Name `xml:"config"`
//	    Database string   `xml:"database" env:"DB_NAME"`
//	    Port     int      `xml:"port"     env:"APP_PORT"`
//	    Debug    bool     `xml:"debug"    env:"DEBUG"`
//	}
//
//	// config.xml contains: <config><database>dev.db</database><port>3000</port></config>
//	// Environment has: DB_NAME=prod.db, APP_PORT=8080
//
//	loader := hotconfig.MustLoadAndWatch(
//	    "config.xml",
//	    loadenv.LoadEnvXML[*Config],
//	    nil, nil, nil, nil,
//	)
//
//	config := loader.Get()
//	// Result: {Database: "prod.db", Port: 8080, Debug: false}
//	// DB_NAME and APP_PORT from environment override XML values
func LoadEnvXML[T any](file fs.File) (config T, err error) {
	err = file.ReadXML(context.Background(), &config)
	if err != nil {
		return *new(T), err
	}
	err = ParseEnv(&config)
	if err != nil {
		return *new(T), err
	}
	return config, nil
}
