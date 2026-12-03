package mqtt

import (
	"fmt"
	"time"

	pahomqtt "github.com/eclipse/paho.mqtt.golang"
)

const mqttConnTimeout = 5 * time.Second

func Connect(brokerUrl string) (pahomqtt.Client, error) {
	opts := pahomqtt.NewClientOptions()

	opts.AddBroker(brokerUrl)
	opts.SetClientID("relay-api")
	opts.SetConnectTimeout(mqttConnTimeout)

	client := pahomqtt.NewClient(opts)
	token := client.Connect()

	if !token.WaitTimeout(mqttConnTimeout) {
		return nil, fmt.Errorf("mqtt connect timeout")
	}
	if err := token.Error(); err != nil {
		return nil, fmt.Errorf("mqtt connect: %w", err)
	}

	return client, nil
}
