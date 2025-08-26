# 🚀 Projeto Go com Kafka (System Monitoring)

# 🐳 Requisitos

- [Docker](https://www.docker.com/)

## 📁 Estrutura dos Serviços (docker-compose.yml)

| Serviço     | Função                                                                 |
| ----------- | ---------------------------------------------------------------------- |
| `zookeeper` | Coordena o cluster Kafka, gerenciando nós e leader elections           |
| `kafka`     | Sistema de mensageria distribuída (broker), armazena e envia mensagens |

## 🐙 Clone ou baixe o projeto

```bash
# SSH
$ git clone git@github.com:IcaroDrumond17/go-kafka.git

# HTTPS
$ git clone https://github.com/IcaroDrumond17/go-kafka.git

$ cd go-kafka
```

## 📁 Estrutura do projeto

```bash
go-kafka-monitoring/
├── README.md
├── Makefile
├── .env.example
├── docker-compose.yml
├── go.mod
├── go.sum
├── bin/                     # binarios gerados pelo build
│   ├── producer
│   └── consumer
├── cmd/
│   ├── consumer/
│   │   └── main.go          # consumer CLI
│   ├── producer/
│   │   └── main.go          # producer CLI
│   └── web/
│       └── main.go          # servidor web + consumer integrado (API)
├── internal/
│   ├── kafka/
│   │   ├── consumer.go      # funções para consumir Kafka
│   │   └── producer.go      # funções para produzir Kafka
│   └── metrics/
│       └── system.go        # coleta de metricas do sistema
└── web/
    └── index.html           # frontend simples (dashboard)

```

## 🟢 Executáveis

```bash
# Gerenciar dependencias GO
$ go mod tidy

# Prieiro copie o env da raiz do projeto para validar as questões de permissões do docker
$ cp .env.example .env

```

### 📦 Containers

```bash
# Subir Kafka + Zookeeper com Docker:
$ make docker-up

# Parar Docker
$ make docker-down

```

### 🔥Kafka

```bash

# Listar topicos
$ make topics-list

# criar topico "system-metrics"
$ make topics-create

# Rodar o Producer:
$ make run-producer

# Rodar o Consumer:
$ make run-consumer

# Build binarios
$ make build-producer
$ make build-consumer

# Executar os binarios
$ ./bin/producer
$ ./bin/consumer

# Dar permissão de execução aos binarios
$ chmod +x bin/producer bin/consumer
```

### 📊 Dashboard

```bash
# Web (http://localhost:8080)
$ make run-web

# Web binario
$ make build-web

# Limpar binarios
$ make clean
```

### ⚡ Link site ByteBytego.com 

📝 para exemplos de casos de uso do kafka

- https://bytebytego.com/guides/top-5-kafka-use-cases
