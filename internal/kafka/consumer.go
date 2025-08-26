package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/icaro/go-kafka-monitoring/internal/metrics"
	kafka "github.com/segmentio/kafka-go"
)

// Le as mensagens do kafka e retorna as metricas
func ReadMetrics(reader *kafka.Reader) (metrics.SystemMetrics, error) {
	msg, err := reader.ReadMessage(context.Background())
	if err != nil {
		return metrics.SystemMetrics{}, err
	}

	var m metrics.SystemMetrics
	err = json.Unmarshal(msg.Value, &m)
	if err != nil {
		return metrics.SystemMetrics{}, err
	}

	return m, nil
}

// formatação da exibição das metricas para ficar legivel
func PrintMetrics(m metrics.SystemMetrics) {
	fmt.Printf(
		"[Timestamp: %s] CPU: %.2f%% | Memória: %.2f/%.2f MB | Disco: %.2f/%.2f GB\n",
		m.Timestamp,
		m.CPUPercent,
		float64(m.MemoryUsed)/1024/1024,
		float64(m.MemoryTotal)/1024/1024,
		float64(m.DiskUsed)/1024/1024/1024,
		float64(m.DiskTotal)/1024/1024/1024,
	)
}
