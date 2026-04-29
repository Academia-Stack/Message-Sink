package main

import (
	"crypto/tls"
	"crypto/x509"

	"log"
	"os"
	"strings"
	"time"

	config "kafka-consumer/constants"
	utils "kafka-consumer/utils"

	"kafka-consumer/model"

	"github.com/segmentio/kafka-go"
)

func main() {
	topics := config.ConfigObj.Topics

	// TODO: Initialize database connection
	utils.InitDB()

	// TODO: Auto-migrate the LogEntry model for each topic's corresponding table
	for _, topic := range topics {
		tableName := strings.ReplaceAll(topic, "-", "_") + "_logs"
		err := utils.DB.Table(tableName).AutoMigrate(&model.DbLogEntry{})
		if err != nil {
			log.Fatalf("Failed to migrate %s: %v", tableName, err)
		}
	}

	// Initialize Kafka consumer with TLS configuration
	keypair, err := tls.LoadX509KeyPair(config.ConfigObj.ServiceKeyCertPath, config.ConfigObj.ServiceKeyPath)
	if err != nil {
		log.Fatalf("Failed to load access key and/or access certificate: %s", err)
	}

	caCert, err := os.ReadFile(config.ConfigObj.CAcertPath)
	if err != nil {
		log.Fatalf("Failed to read CA certificate file: %s", err)
	}

	caCertPool := x509.NewCertPool()
	ok := caCertPool.AppendCertsFromPEM(caCert)
	if !ok {
		log.Fatalf("Failed to parse CA certificate file: %s", err)
	}

	dialer := &kafka.Dialer{
		Timeout:   10 * time.Second,
		DualStack: true,
		TLS: &tls.Config{
			Certificates: []tls.Certificate{keypair},
			RootCAs:      caCertPool,
		},
	}

	for _, topic := range topics {
		println(topic)
		go utils.ConsumeTopic(topic, dialer) // Start a goroutine (new thread) for each topic
	}

	// Block the main thread indefinitely to keep the program running
	select {}
}
