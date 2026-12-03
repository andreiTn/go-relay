package config

import (
	"fmt"
	"os"
)

type Config struct {
	DatabaseUrl string
	ApiUrl      string
	MqttUrl     string
}

const (
	apiUrl = ":8080"
)

func Load() (Config, error) {
	databaseUrl := os.Getenv("DATABASE_URL")
	if databaseUrl == "" {
		return Config{}, fmt.Errorf("missing DATABASE_URL")
	}

	mqttUrl := os.Getenv("MQTT_URL")
	if mqttUrl == "" {
		return Config{}, fmt.Errorf("missing MQTT_URL")
	}

	return Config{
		ApiUrl:      apiUrl,
		DatabaseUrl: databaseUrl,
		MqttUrl:     mqttUrl,
	}, nil
}
