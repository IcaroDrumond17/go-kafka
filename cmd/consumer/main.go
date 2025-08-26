package main

import (
	"fmt"
	"log"
	"os"

	"github.com/icaro/go-kafka-monitoring/internal/kafka"
	kafkago "github.com/segmentio/kafka-go"
)

func main() {
	brokerHost := os.Getenv("KAFKA_BROKER_HOST")
	brokerPort := os.Getenv("KAFKA_BROKER_PORT")
	topic := os.Getenv("KAFKA_TOPIC")
	group := os.Getenv("KAFKA_GROUP")

	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers: []string{brokerHost + ":" + brokerPort},
		Topic:   topic,
		GroupID: group,
	})

	defer reader.Close()

	fmt.Println("Kafka Consumer iniciado. Aguardando métricas...")

	for {
		metric, err := kafka.ReadMetrics(reader)
		if err != nil {
			log.Printf("Erro ao ler métrica: %v", err)
			continue
		}

		kafka.PrintMetrics(metric)
	}
}
