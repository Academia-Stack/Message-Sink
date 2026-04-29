package constants

import (
	_ "kafka-consumer/constants/config-utils" // for loading environment variables
	configutils "kafka-consumer/constants/config-utils"
	"os"
	"strings"
)

var basePath = os.Getenv("CERTI_DIR")

type AppConfig struct {
	KafkaBrokers       string
	Port               uint16
	Topics             []string
	CAcertPath         string
	ServiceKeyPath     string
	ServiceKeyCertPath string
}

var ConfigObj = AppConfig{
	KafkaBrokers:       os.Getenv("KAFKA_BROKER"),
	Port:               configutils.GetPort("KAFKA_PORT"),
	Topics:             strings.Split(os.Getenv("KAFKA_TOPICS"), ","),
	CAcertPath:         basePath + "/ca.pem",
	ServiceKeyPath:     basePath + "/service.key",
	ServiceKeyCertPath: basePath + "/service.cert",
}
