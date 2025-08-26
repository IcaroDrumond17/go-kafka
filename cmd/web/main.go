package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/icaro/go-kafka-monitoring/internal/kafka"
	"github.com/icaro/go-kafka-monitoring/internal/metrics"
	kafkago "github.com/segmentio/kafka-go"
)

var (
	metricsStore []metrics.SystemMetrics
	mu           sync.Mutex
)

func main() {
	dashboard := os.Getenv("KAFKA_WEB_DASHBOARD")
	dashboardPort := os.Getenv("KAFKA_WEB_DASHBOARD_PORT")

	// Kafka Consumer
	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "metrics-topic",
		GroupID: "metrics-web",
	})
	defer reader.Close()

	// Threads - Rodar consumer em goroutine
	go func() {
		for {
			m, err := kafka.ReadMetrics(reader)
			if err != nil {
				log.Println("Erro ao ler métrica:", err)
				continue
			}
			mu.Lock()
			metricsStore = append(metricsStore, m)
			if len(metricsStore) > 100 { // limite para 100 ultrimas metricas
				metricsStore = metricsStore[1:]
			}
			mu.Unlock()
		}
	}()

	// req para retonar metricas
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(metricsStore)
	})

	// servidor web simples
	http.Handle("/", http.FileServer(http.Dir("./web")))

	log.Println("Servidor rodando em " + dashboard)
	http.ListenAndServe(":"+dashboardPort, nil)
}
