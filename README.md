# balance-service

> Repositório `event-driven-transactions`. O nome do repo e o module path ficaram os mesmos; o serviço agora é o **balance-service**.

Read model de saldo e extrato. Consome `transaction.created` publicado pelo [ledger-service](https://github.com/Julia-Marcal/financial-ledger) e mantém uma projeção no **próprio banco**. Não escreve transações e não lê o banco do ledger.

| Serviço | Repo | Responsabilidade | Banco |
|---|---|---|---|
| ledger-service | `financial-ledger` | Escrita: contas, transações, idempotência | `ledger` (Mongo :27017) |
| **balance-service** | `event-driven-transactions` (este) | Leitura: saldo e extrato | `balance` (Mongo :27018) |

## Como funciona

```
exchange "transactions" (topic)
   │  routing key transactions.created
   ▼
fila balance-service.transaction-created
   │
   ▼
consumer ──▶ transação Mongo:
               1. processed_events  (insert event_id → dedupe)
               2. balances          ($inc no saldo, upsert)
               3. statements        (linha do extrato)
```

- **Idempotência:** `processed_events._id = event_id`. Um evento repetido não altera o saldo.
- **Ordem:** o saldo usa `$inc`, que é comutativo. Eventos fora de ordem chegam ao mesmo saldo.
- **Consistência eventual:** o saldo aparece depois que o evento é consumido. Uma conta sem eventos responde 404.

## Contrato consumido

`internal/events/transaction_created.go` é a visão deste serviço do contrato v1, sem código compartilhado com o ledger. O fixture em `internal/events/testdata/` é uma cópia do fixture do ledger; atualize os dois juntos quando o contrato mudar.

## Rodando

O RabbitMQ sobe pelo compose do ledger-service.

```bash
docker compose up -d   # Mongo da projeção (replica set rs1, porta 27018)
docker compose exec -T mongodb mongosh "mongodb://localhost:27017/balance?directConnection=true" < migrations/001_create_projection_collections.js
cp .env.template .env && set -a && . ./.env && set +a
go run ./cmd/api
```

## API (somente leitura)

Base: `http://localhost:8081/api/v1`

| Método | Rota | Descrição |
|---|---|---|
| GET | `/accounts/:accountId/balance` | Saldo projetado (centavos) |
| GET | `/accounts/:accountId/statement?from=&to=` | Extrato (RFC3339) |

## Roadmap

- [x] Projeção de saldo e extrato com banco próprio
- [x] Dedupe por `event_id` em `processed_events`
- [ ] Corrigir ack/nack do consumer (`TODO(semana 1)` em `consumer.go`)
- [ ] Retry com backoff e DLQ
- [ ] Graceful shutdown esperando os workers
- [ ] Testes de integração com testcontainers
- [ ] Rebuild da projeção por replay (Kafka)
- [ ] Snapshots
