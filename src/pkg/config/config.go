package config

import (
	"fmt"
	"log"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

type (
	Config struct {
		Server      *ServerConfig
		Db          *DbConfig
		Swagger     *SwaggerConfig
		Logger      *LoggerConfig
		CORS        *CORSConfig
		RedisConfig *RedisConfig
	}

	ServerConfig struct {
		ReadBufferSize int `mapstructure:"READ_BUFFER_SIZE"`
	}

	DbConfig struct {
		SSLMode         string `mapstructure:"DB_SSLMODE"`
		Dns             string `mapstructure:"DB_DNS"`
		SSLRootCertPath string `mapstructure:"DB_SSLROOTCERT_PATH"`
		SSLKeyPath      string `mapstructure:"DB_SSLKEY_PATH"`
		SSLCertPath     string `mapstructure:"DB_SSLCERT_PATH"`
		DbName          string `mapstructure:"DB_NAME"`
		DbSecret        string `mapstructure:"DB_PASSWORD"`
		DbUser          string `mapstructure:"DB_USER"`
		DbPort          string `mapstructure:"DB_PORT"`
		DbHost          string `mapstructure:"DB_HOST"`
	}

	SwaggerConfig struct {
		Enabled bool `mapstructure:"SWAGGER_ENABLED"`
	}

	LoggerConfig struct {
		Enabled bool `mapstructure:"LOGGER_ENABLED"`
	}

	CORSConfig struct {
		AllowOrigins     string `mapstructure:"CORS_ALLOW_ORIGINS"`
		AllowMethods     string `mapstructure:"CORS_ALLOW_METHODS"`
		AllowHeaders     string `mapstructure:"CORS_ALLOW_HEADERS"`
		AllowCredentials bool   `mapstructure:"CORS_ALLOW_CREDENTIALS"`
	}

	RedisConfig struct {
		RedisHost        string `mapstructure:"REDIS_HOST"`
		RedisPassword    string `mapstructure:"REDIS_PASS"`
		RedisTLSCa       string `mapstructure:"REDIS_TLS_CA"`
		RedisTLSCert     string `mapstructure:"REDIS_TLS_CERT"`
		RedisTLSKey      string `mapstructure:"REDIS_TLS_KEY"`
		RedisTLSInsecure bool   `mapstructure:"REDIS_TLS_INSECURE"`
		RedisAppPrefix   string `mapstructure:"REDIS_APP_PREFIX"`
	}
)

var (
	once           sync.Once
	configInstance *Config
)

func initViper(configPath string) *viper.Viper {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("json")
	v.AddConfigPath(configPath)
	v.AutomaticEnv()
	return v
}

func loadAllConfigs(v *viper.Viper) *Config {
	return &Config{
		Server:  unmarshal(v, &ServerConfig{}),
		Db:      unmarshal(v, &DbConfig{}),
		Swagger: unmarshal(v, &SwaggerConfig{}),
		Logger:  unmarshal(v, &LoggerConfig{}),
		CORS:    unmarshal(v, &CORSConfig{}),
	}
}

func unmarshal[T any](v *viper.Viper, target T) T {
	if err := v.Unmarshal(target); err != nil {
		log.Printf("Error loading %T: %s", target, err)
	}
	return target
}

func GetConfig(configPath string) (*Config, error) {
	once.Do(func() {
		v := initViper(configPath)

		if err := v.ReadInConfig(); err != nil {
			log.Printf("Error reading config file: %s", err)
			return
		}

		configInstance = loadAllConfigs(v)

		v.WatchConfig()
		v.OnConfigChange(func(e fsnotify.Event) {
			log.Printf("Config file changed: %s", e.Name)
		})

		log.Println("Configuration loaded successfully.")
	})

	if configInstance == nil {
		return nil, fmt.Errorf("failed to load configuration")
	}
	return configInstance, nil
}
