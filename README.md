# Notification Microservice Demo

Microserviço de notificações em Go com Kafka e WhatsApp (Evolution API).

## 🚀 Quick Start

### Pré-requisitos
- Go 1.23+
- Docker & Docker Compose
- WhatsApp para conectar via QR Code

### 1. Subir Infraestrutura
```powershell
docker-compose up -d
```

### 2. Conectar WhatsApp
1. Acesse: `http://localhost:8021/manager`
2. Escaneie o QR Code da instância `minha-instancia`
3. Aguarde status "open"

### 3. Iniciar Serviços
```powershell
# Terminal 1 - Worker
.\run-worker.ps1

# Terminal 2 - API
.\run-api.ps1
```

### 4. Testar
```powershell
# Health check
Invoke-RestMethod -Uri "http://localhost:8080/health"

# Enviar mensagem WhatsApp
$body = @{
  channel = "whatsapp"
  to = "5521999999999"
  message = "Olá! Teste do microserviço 🚀"
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/notifications" `
  -Method POST `
  -ContentType "application/json" `
  -Body $body
```

## 📋 Arquitetura

```
Cliente (REST) → API → Kafka → Worker → Evolution API → WhatsApp
```

**Componentes:**
- **API**: Recebe requests e publica no Kafka (porta 8080)
- **Worker**: Consome Kafka e envia mensagens
- **Kafka**: Message broker assíncrono
- **Evolution API**: Integração WhatsApp (porta 8021)

## 📡 API Endpoints

### `GET /health`
```json
{ "status": "healthy", "service": "notification-api" }
```

### `POST /notifications`
```json
{
  "channel": "whatsapp",
  "to": "5521999999999",
  "message": "Sua mensagem aqui"
}
```

**Resposta:**
```json
{
  "status": "queued",
  "id": "uuid-da-notificação"
}
```

**Canais suportados:** `whatsapp`, `email`, `sms`, `push` (email/sms/push são simulados)

## 🔧 Configuração (.env)

```env
# Kafka
KAFKA_BROKER=localhost:9092
CONSUMER_GROUP=notification-workers

# API
SERVER_PORT=8080

# Evolution API
EVOLUTION_ENABLED=true
EVOLUTION_API_KEY=SUA_CHAVE_SECRETA_AQUI
EVOLUTION_INSTANCE_NAME=minha-instancia
EVOLUTION_BASE_URL=http://localhost:8021
```

## 🧪 Testes

### Executar Testes
```powershell
# Todos os testes
.\test.ps1

# Com cobertura (abre navegador)
.\test-coverage.ps1

# Pacote específico
go test ./api/handlers -v
```

### Cobertura
| Componente | Cobertura |
|------------|-----------|
| `api/handlers` | 100% |
| `api/adapters` | 86.7% |
| `worker/processors` | 80% |

## 🐛 Troubleshooting

### Worker não consome mensagens
```powershell
# Verificar containers
docker ps

# Criar tópico (se necessário)
docker exec -it notification-demo-kafka-1 kafka-topics --create --topic notifications --bootstrap-server localhost:9092
```

### WhatsApp não envia
```powershell
# Verificar conexão
curl -H "apikey: SUA_CHAVE_SECRETA_AQUI" http://localhost:8021/instance/connectionState/minha-instancia
```
Status deve ser `"state": "open"`. Reconecte via QR Code se necessário.

### Erro "Database provider invalid"
```powershell
docker-compose down -v
docker-compose up -d
```

## 📊 Monitoramento

```powershell
# Listar tópicos Kafka
docker exec -it notification-demo-kafka-1 kafka-topics --list --bootstrap-server localhost:9092

# Ver mensagens no Kafka
docker exec -it notification-demo-kafka-1 kafka-console-consumer --topic notifications --from-beginning --bootstrap-server localhost:9092

# Logs
docker-compose logs -f
```

## 📁 Estrutura

```
notification-demo/
├── api/                    # Producer (REST → Kafka)
│   ├── handlers/          # HTTP handlers
│   ├── kafka/             # Kafka producer
│   └── main.go
├── worker/                # Consumer (Kafka → WhatsApp)
│   ├── processors/        # Processadores de mensagens
│   ├── kafka/             # Kafka consumer
│   └── main.go
├── docker-compose.yml     # Infraestrutura
└── .env                   # Configurações
```

## 🎯 Tecnologias

Go 1.23 • Gin • Sarama (Kafka) • Evolution API v1.7.4 • Docker
