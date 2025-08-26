package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/icaro/go-kafka-monitoring/internal/kafka"
	"github.com/icaro/go-kafka-monitoring/internal/metrics"
	kafkago "github.com/segmentio/kafka-go"
)

const MAX_METRICS int = 10

func main() {
	brokerHost := os.Getenv("KAFKA_BROKER_HOST")
	brokerPort := os.Getenv("KAFKA_BROKER_PORT")
	topic := os.Getenv("KAFKA_TOPIC")

	writer := &kafkago.Writer{
		Addr:     kafkago.TCP(brokerHost + ":" + brokerPort),
		Topic:    topic,
		Balancer: &kafkago.LeastBytes{},
	}

	defer writer.Close()

	fmt.Println("Kafka Producer iniciado. Enviando métricas...")

	for i := 1; i <= MAX_METRICS; i++ {
		// Mmetricas reais
		data := metrics.CollectMetrics()

		// Enviar metricas
		if err := kafka.SendMetrics(writer, data); err != nil {
			log.Printf("Erro ao enviar métrica: %v", err)
		}

		time.Sleep(2 * time.Second)
	}
}
