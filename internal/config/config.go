package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	DatabaseUrl string
	ApiUrl      string
	MqttUrl     string
	WorkerPool  int
}

const (
	apiUrl            = ":8080"
	defaultWorkerPool = "4"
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

	workerPool := os.Getenv("WORKER_POOL")
	if workerPool == "" {
		workerPool = defaultWorkerPool
	}

	wp, err := strconv.Atoi(workerPool)
	if err != nil {
		wp = 4
	}

	return Config{
		ApiUrl:      apiUrl,
		DatabaseUrl: databaseUrl,
		MqttUrl:     mqttUrl,
		WorkerPool:  wp,
	}, nil
}
