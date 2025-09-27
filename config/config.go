package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Alpha  float64            `mapstructure:"alpha"`
	Beta   float64            `mapstructure:"beta"`
	Coeffs map[string]float64 `mapstructure:"coeffs"`
}

func LoadConfig() *Config {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./config")

	v.SetEnvPrefix("RANKER")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		log.Printf("⚠️ No config.yaml found, relying on ENV only: %v", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		log.Fatalf("Failed to unmarshal config: %v", err)
	}

	return &cfg
}
