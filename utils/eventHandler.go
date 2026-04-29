package utils

import (
	"kafka-consumer/model"
	"log"
	"strings"

	"gorm.io/gorm/clause"
)

// Handler function type (dependency injection, welcome to adulthood)
type EventHandler func(event model.DbLogEntry)
type EventProcessor func(event model.DbLogEntry, topic string)

var DisplayLog EventHandler = func(event model.DbLogEntry) {
	// For now, just display contents

	println("---- Log Entry ----")
	println("LogID:", event.LogID.String())
	println("Timestamp:", event.Timestamp.String())

	println("Message:", event.Message)
	println("EndPoint:", event.EndPoint)
	println("Method:", event.Method)
	println("ExceptionClass:", event.ExceptionClass)

	println("-------------------")
}

var ProcessMessage EventProcessor = func(event model.DbLogEntry, topic string) {
	// Process the log entry (e.g., save to database, forward to another service, etc.)
	DisplayLog(event)

	// Here you can add your actual processing logic, such as saving to a database or sending to another service
	tableName := strings.ReplaceAll(topic, "-", "_") + "_logs"

	DB.Table(tableName).Clauses(clause.OnConflict{
		DoNothing: true, // eat 5 star do nothing
	}).Create(&event) // always pass by reference to avoid unnecessary copying
	log.Printf("[%s] Log entry processed and saved to database", topic)
}
