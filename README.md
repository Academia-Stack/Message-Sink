# Kafka Log Consumer Service

## Overview

The Kafka Log Consumer Service is a Go-based microservice that acts as a sink for application logs published to Kafka topics. It is responsible for consuming log events from multiple topics, transforming them into a structured format, and persisting them into a PostgreSQL database.
***
## Key Features

* Consumption of log events from multiple Kafka topics
* Support for secure Kafka connections (SSL/TLS)
* Dynamic routing of logs to database tables based on topic name
* Idempotent processing using unique event identifiers (UUID)
* Automatic schema migration using GORM
***
## Architecture

The service is designed with a modular approach:

* **Kafka Consumer Layer** for message ingestion
* **Event Handler** for deserialization and processing
* **Mapper Layer** for converting incoming events to database models
* **Database Layer (GORM)** for persistence
* **Configuration Layer** for environment-driven setup
***
## Data Flow

1. Log events are produced by upstream services and published to Kafka topics.
2. The consumer subscribes to configured topics and reads messages.
3. Each message is deserialized into a structured log object.
4. The log is mapped to a database entity and stored in a topic-specific table.
5. Offsets are committed only after successful persistence to ensure reliability.
***
## Logging Model

Each log entry contains:

* Unique identifier (UUID)
* Timestamp
* Message and metadata (endpoint, method, exception type)

This enables idempotent writes and prevents duplicate entries during reprocessing.
***
## Database Strategy

* Tables are created dynamically based on topic names (e.g., `inventory_errors_topic_logs`)
* Schema consistency is maintained across all log tables
* Automatic migration ensures tables are created if not present
***
## Deployment

The service is containerizable and configured via environment variables. It is designed to run as a long-lived process, continuously consuming and processing Kafka messages.
***
## Summary

The Kafka Log Consumer Service provides a reliable and scalable mechanism for centralized log ingestion and persistence. It decouples log generation from storage, enabling better observability and fault tolerance across the system.

***
