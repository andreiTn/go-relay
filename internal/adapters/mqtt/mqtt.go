package mqtt

import (
	"encoding/json"
	"fmt"
	"relay/internal/domain"
	"time"

	pahomqtt "github.com/eclipse/paho.mqtt.golang"
)

type eventMessage struct {
	AccountID  string    `json:"account_id"`
	EventID    string    `json:"event_id"`
	Units      int       `json:"units"`
	OccurredAt time.Time `json:"occurred_at"`
}

type Delivery struct {
	Payload []byte
	ack     func()
}

const (
	mqttConnTimeout     = 5 * time.Second
	MqttApiClientId     = "relay-api"
	MqttWorkerClientId  = "relay-worker"
	MqttEventsTopic     = "relay/events"
	MqttStatementsTopic = "relay/statements"
)

func (d Delivery) Ack() { d.ack() }

func Connect(brokerUrl string) (pahomqtt.Client, error) {
	opts := pahomqtt.NewClientOptions()

	opts.AddBroker(brokerUrl)
	opts.SetClientID(MqttApiClientId)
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

func Publish(client pahomqtt.Client, event domain.Event) error {
	body, err := json.Marshal(eventMessage{
		AccountID:  event.AccountID,
		EventID:    event.EventID,
		Units:      event.Units,
		OccurredAt: event.OccurredAt,
	})
	if err != nil {
		return err
	}

	token := client.Publish(MqttEventsTopic, 1, false, body)
	if !token.WaitTimeout(mqttConnTimeout) {
		return fmt.Errorf("mqtt publish timeout")
	}

	if err := token.Error(); err != nil {
		return fmt.Errorf("mqtt publish: %w", err)
	}

	return nil
}

func PublishStatement(client pahomqtt.Client, id string) error {
	body, err := json.Marshal(struct {
		ID string `json:"id"`
	}{ID: id})
	if err != nil {
		return err
	}

	token := client.Publish(MqttStatementsTopic, 1, false, body)
	if !token.WaitTimeout(mqttConnTimeout) {
		return fmt.Errorf("mqtt publish timeout")
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("mqtt publish: %w", err)
	}
	return nil
}

func ConnectWorker(brokerURL string) (pahomqtt.Client, error) {
	opts := pahomqtt.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(MqttWorkerClientId)
	opts.SetCleanSession(false)
	opts.SetOrderMatters(true)
	opts.SetAutoAckDisabled(true)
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

func Subscribe(client pahomqtt.Client, jobs chan<- Delivery) error {
	token := client.Subscribe(MqttEventsTopic, 1, func(_ pahomqtt.Client, msg pahomqtt.Message) {
		jobs <- Delivery{Payload: msg.Payload(), ack: msg.Ack}
	})

	if !token.WaitTimeout(mqttConnTimeout) {
		return fmt.Errorf("mqtt subscribe timeout")
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("mqtt subscribe: %w", err)
	}
	return nil
}

func SubscribeStatements(client pahomqtt.Client, jobs chan<- Delivery) error {
	token := client.Subscribe(MqttStatementsTopic, 1, func(_ pahomqtt.Client, msg pahomqtt.Message) {
		jobs <- Delivery{Payload: msg.Payload(), ack: msg.Ack}
	})
	if !token.WaitTimeout(mqttConnTimeout) {
		return fmt.Errorf("mqtt subscribe timeout")
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("mqtt subscribe: %w", err)
	}
	return nil
}

func DecodeStatement(payload []byte) (string, error) {
	var body struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(payload, &body); err != nil {
		return "", err
	}
	if body.ID == "" {
		return "", fmt.Errorf("missing statement id")
	}
	return body.ID, nil
}

func Decode(payload []byte) (domain.Event, error) {
	var body eventMessage
	if err := json.Unmarshal(payload, &body); err != nil {
		return domain.Event{}, err
	}
	return domain.Event{
		AccountID:  body.AccountID,
		EventID:    body.EventID,
		Units:      body.Units,
		OccurredAt: body.OccurredAt,
	}, nil

}
