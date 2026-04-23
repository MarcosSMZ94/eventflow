# EventFlow

EventFlow e um projeto pessoal para estudar mensageria e observabilidade com Go.

O foco principal e entender, na pratica:

- publicacao de eventos com NATS
- desenho de APIs simples orientadas a eventos
- instrumentacao com OpenTelemetry
- monitoramento com Prometheus + Grafana
- analise de traces com Jaeger

## Objetivos de aprendizado

- construir um fluxo de eventos simples e rastreavel
- medir latencia HTTP e latencia de publicacao no broker
- comparar comportamento com payloads pequenos e grandes (ex.: 20MB)
- ter um ambiente local reproduzivel com Docker Compose

## Estrutura do repositorio

- order/: API de pedidos + publicacao de eventos + metricas e traces
- client/: consumidor simples de eventos NATS para visualizacao no terminal

## Arquitetura (visao geral)

1. A API recebe POST /orders.
2. O servico publica eventos nos topicos NATS:
   - orders.created
   - orders.notifications
3. O Prometheus faz scrape de /metrics da API.
4. O Grafana mostra dashboards com latencia, throughput e erros.
5. O Jaeger recebe traces OTLP da API.

## Stack utilizada

- Go 1.25
- Gin (HTTP)
- NATS
- OpenTelemetry (traces)
- Prometheus (metricas)
- Grafana (dashboards)
- Jaeger (traces)
- Docker Compose

## Como subir tudo

Pre-requisitos:

- Docker + Docker Compose

Na pasta order/, rode:

    docker compose up -d --build

Isso sobe:

- order-api em http://localhost:8080
- NATS em localhost:4222 (monitor em 8222)
- Prometheus em http://localhost:9090
- Grafana em http://localhost:3000
- Jaeger em http://localhost:16686

Para parar:

    docker compose down

## Observabilidade pronta por padrao

### Metricas expostas pela API

Endpoint:

- GET /metrics

Metricas principais:

- order_http_requests_total
- order_http_request_duration_seconds
- order_business_orders_created_total
- order_business_order_create_errors_total
- order_nats_publish_duration_seconds

### Grafana provisionado automaticamente

Ao subir o Compose, o Grafana ja entra com:

- datasource Prometheus default
- dashboard inicial Order Overview

Login padrao:

- usuario: admin
- senha: admin

### Tracing com OpenTelemetry

A API exporta traces OTLP para Jaeger (all-in-one) usando as variaveis:

- OTEL_ENABLED=true
- OTEL_SERVICE_NAME=order-api
- OTEL_EXPORTER_OTLP_ENDPOINT=jaeger:4317
- OTEL_EXPORTER_OTLP_INSECURE=true

## Teste rapido de API

Criar pedido:

    curl -X POST http://localhost:8080/orders -H "Content-Type: application/json" -d "{\"id\":\"123\",\"text\":\"hello\"}"

Resposta esperada:

    {"message":"Order created successfully"}


## Queries uteis no Grafana/Prometheus

Latencia media de publish NATS por topico (ms):

    (sum(rate(order_nats_publish_duration_seconds_sum[1m])) by (topic) / sum(rate(order_nats_publish_duration_seconds_count[1m])) by (topic)) * 1000

P95 de publish NATS por topico (ms):

    histogram_quantile(0.95, sum(rate(order_nats_publish_duration_seconds_bucket{status="success"}[5m])) by (le, topic)) * 1000

Erros de publish por topico/status:

    sum(rate(order_nats_publish_duration_seconds_count{status!="success"}[5m])) by (topic, status)

## Consumidor simples (client)

Na pasta client/, voce pode executar um subscriber para visualizar eventos no terminal.

Exemplo:

    go run .

Variaveis uteis:

- NATS_URL (padrao: nats://localhost:4222)
- ORDER_TOPIC (padrao: >)

