package cmd

import (
	"log"

	"github.com/AntonyIS-chain/psdt-api-service/config"
	"github.com/AntonyIS-chain/psdt-api-service/internal/adapters/app/handlers"
	"github.com/AntonyIS-chain/psdt-api-service/internal/adapters/db"
	"github.com/AntonyIS-chain/psdt-api-service/internal/adapters/kafka"
	"github.com/AntonyIS-chain/psdt-api-service/internal/adapters/logging"
	"github.com/AntonyIS-chain/psdt-api-service/internal/core/services"
)

func RunService() {

	conf, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	logrusLogger := logging.NewLogrusLogger()
	kafkaLogger := logging.NewKafkaLogger("localhost:9092", "logs-topic")

	logger := logging.NewCompositeLogger(logrusLogger, kafkaLogger)

	logger.Info("Service started", map[string]interface{}{
		"mdule": "main",
	})

	producer := kafka.NewKafkaProducer([]string{"localhost:9092"}, "api.events")

	// Initialize DB client
	dbClient, err := db.NewDBClient(conf)
	if err != nil {
		log.Fatalf("Failed to initialize DB client: %v", err)
	}

	// Repos
	APIRepo := db.NewAPIRepository(dbClient.DB)

	APISvc := services.NewAPIManagementService(APIRepo, logger, producer)

	handlers.InitGinRoutes(APISvc, conf)

}
