package utils

import (
	"context"
	"encoding/json"
	"fmt"
	config "kafka-consumer/constants"
	"kafka-consumer/model"
	"log"

	"github.com/segmentio/kafka-go"
)

func ConsumeTopic(topic string, dialer *kafka.Dialer) {
	log.Printf("Starting consumer for topic: %s", topic)

	consumer := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{fmt.Sprintf("%s:%d", config.ConfigObj.KafkaBrokers, config.ConfigObj.Port)},
		Topic:   topic,
		Dialer:  dialer,
	})

	for {
		message, err := consumer.ReadMessage(context.Background())

		if err != nil {
			log.Printf("[%s] Could not read message: %s", topic, err)
			continue
		}

		log.Printf("[%s] Got message: %s", topic, string(message.Key))
		log.Printf("[%s] Message value: %s", topic, string(message.Value))

		var logEntry model.DbLogEntry
		if err := json.Unmarshal(message.Value, &logEntry); err != nil {
			log.Printf("[%s] Failed to unmarshal: %s", topic, err)
			continue
		}

		ProcessMessage(logEntry, topic)
	}
}
