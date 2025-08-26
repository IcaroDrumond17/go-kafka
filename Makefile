# Makefile para o projeto Go + Kafka Monitoring

# Variáveis
GO=go
PRODUCER=cmd/producer/main.go
CONSUMER=cmd/consumer/main.go
WEB=cmd/web/main.go
KAFKA_CONTAINER=kafka:9092
N_PARTITIONS=1
N_REP_FACTOR=1
ENV_FILE=.env

# Rodar com variáveis de ambiente
define RUN_WITH_ENV
bash -c 'set -a && source $(ENV_FILE) && set +a && $(GO) run $(1)'
endef

# Rodar o Producer
.PHONY: run-producer
run-producer:
	@$(call RUN_WITH_ENV,$(PRODUCER))

# Rodar o Consumer
.PHONY: run-consumer
run-consumer:
	@$(call RUN_WITH_ENV,$(CONSUMER))

# Rodar o Web
.PHONY: run-web
run-web:
	@$(call RUN_WITH_ENV,$(WEB))

# Build do Producer
.PHONY: build-producer
build-producer:
	$(GO) build -o bin/producer $(PRODUCER)

# Build do Consumer
.PHONY: build-consumer
build-consumer:
	$(GO) build -o bin/consumer $(CONSUMER)

# Build do Web
.PHONY: build-web
build-web:
	$(GO) build -o bin/web $(WEB)

# Docker Compose (Kafka + Zookeeper)
.PHONY: docker-up
docker-up:
	docker compose up -d

.PHONY: docker-down
docker-down:
	docker compose down

# Limpar binários
.PHONY: clean
clean:
	rm -rf bin/*

# Kafka tópicos
.PHONY: topics-list
topics-list:
	docker exec -it kafka kafka-topics --list --bootstrap-server $(KAFKA_CONTAINER)

.PHONY: topics-create
topics-create:
	docker exec -it kafka kafka-topics --create --topic system-metrics --bootstrap-server $(KAFKA_CONTAINER) --partitions $(N_PARTITIONS) --replication-factor $(N_REP_FACTOR)
