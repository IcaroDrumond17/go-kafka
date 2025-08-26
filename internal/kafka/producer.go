package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/icaro/go-kafka-monitoring/internal/metrics"
	kafka "github.com/segmentio/kafka-go"
)

// Envia metricas
func SendMetrics(writer *kafka.Writer, metricsData metrics.SystemMetrics) error {
	data, err := json.Marshal(metricsData)
	if err != nil {
		return err
	}

	err = writer.WriteMessages(context.Background(),
		kafka.Message{
			Key:   []byte(metricsData.Timestamp),
			Value: data,
		},
	)

	if err != nil {
		return err
	}

	fmt.Println("Métrica enviada:", string(data))
	return nil
}
