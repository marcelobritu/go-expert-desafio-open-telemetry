# Sistema de Temperatura por CEP com OpenTelemetry e Zipkin

Sistema distribuído em Go que recebe um CEP, identifica a cidade e retorna o clima atual (temperatura em graus celsius, fahrenheit e kelvin) com implementação de tracing distribuído usando OpenTelemetry e Zipkin.

## Arquitetura

O sistema é composto por três serviços:

- **Service A (Port 8080)**: Responsável por receber e validar o CEP do usuário
- **Service B (Port 8081)**: Responsável por buscar a localização via ViaCEP e consultar o clima via WeatherAPI
- **Zipkin (Port 9411)**: Sistema de tracing distribuído para observabilidade

## Requisitos

- Docker e Docker Compose
- Chave de API do WeatherAPI (gratuita em https://www.weatherapi.com/)

## Como Executar

### 1. Obter API Key do WeatherAPI

Acesse https://www.weatherapi.com/signup.aspx e crie uma conta gratuita para obter sua API Key.

### 2. Configurar Ambiente

```bash
# Criar arquivo .env com sua API Key
echo "WEATHER_API_KEY=sua_chave_aqui" > .env
```

### 3. Executar com Docker Compose

```bash
# Build e start dos serviços
docker-compose up --build

# Ou em background
docker-compose up --build -d
```

### 4. Testar

```bash
# Teste com CEP válido (Av. Paulista, São Paulo)
curl -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep":"01310100"}'

# Resposta esperada:
# {
#   "city": "São Paulo",
#   "temp_C": 28.5,
#   "temp_F": 83.3,
#   "temp_K": 301.5
# }
```

### 5. Visualizar Traces no Zipkin

Acesse http://localhost:9411 no navegador para visualizar os traces distribuídos.

## Exemplos de Teste

### CEP Válido
```bash
curl -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep":"01310100"}'
```

### CEP Inválido (formato incorreto)
```bash
curl -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep":"123"}'

# Resposta: {"message": "invalid zipcode"} - Status 422
```

### CEP Não Encontrado
```bash
curl -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep":"99999999"}'

# Resposta: {"message": "can not find zipcode"} - Status 404
```

## Comandos Úteis

```bash
# Ver logs
docker-compose logs -f

# Parar os serviços
docker-compose down

# Reiniciar
docker-compose restart

# Limpar tudo
docker-compose down -v
```

## Estrutura do Projeto

```
.
├── service-a/              # Service A (validação de CEP)
│   ├── main.go
│   └── Dockerfile
├── service-b/              # Service B (orquestração)
│   ├── main.go
│   ├── Dockerfile
│   └── internal/
│       ├── config/
│       ├── handlers/
│       ├── interfaces/
│       ├── models/
│       └── services/
├── docker-compose.yml      # Orquestração dos serviços
├── Makefile               # Comandos úteis
├── test.sh                # Script de testes
└── README.md              # Este arquivo
```

## Tecnologias Utilizadas

- Go 1.21
- Chi Router
- godotenv (configuração)
- OpenTelemetry SDK
- Zipkin
- Docker & Docker Compose
- ViaCEP API
- WeatherAPI

## Observabilidade

O sistema implementa tracing distribuído com OpenTelemetry, exportando spans para o Zipkin:

- **Service A**: Validação de CEP e encaminhamento
- **Service B**: Busca de localização (ViaCEP) e temperatura (WeatherAPI)

Cada requisição gera um trace completo que pode ser visualizado no Zipkin, mostrando:
- Tempo total de execução
- Tempo gasto em cada serviço
- Tempo de chamadas externas
- Propagação de contexto entre serviços

## Requisitos Atendidos

### Service A
- ✅ Recebe POST com JSON `{"cep": "29902555"}`
- ✅ Valida se é string com 8 dígitos
- ✅ Encaminha para Service B via HTTP
- ✅ Retorna 422 + "invalid zipcode" se inválido

### Service B
- ✅ Recebe CEP válido de 8 dígitos
- ✅ Busca localização via ViaCEP
- ✅ Busca temperatura via WeatherAPI
- ✅ Converte temperaturas (C, F, K)
- ✅ Retorna 200 com dados completos em sucesso
- ✅ Retorna 422 + "invalid zipcode" se inválido
- ✅ Retorna 404 + "can not find zipcode" se não encontrado

### OpenTelemetry + Zipkin
- ✅ Tracing distribuído entre Service A e Service B
- ✅ Span para busca de CEP
- ✅ Span para busca de temperatura
- ✅ Visualização completa no Zipkin

## Fórmulas de Conversão

- **Celsius para Fahrenheit**: `F = C × 1.8 + 32`
- **Celsius para Kelvin**: `K = C + 273`

## Troubleshooting

### Erro: "WEATHER_API_KEY é obrigatória"
- Certifique-se de ter criado o arquivo `.env` com a chave da WeatherAPI

### Erro: "service unavailable"
- Verifique se todos os serviços estão rodando: `docker-compose ps`
- Aguarde alguns segundos para os serviços iniciarem completamente

### Traces não aparecem no Zipkin
- Aguarde alguns segundos após fazer requisições
- Atualize a página do Zipkin
- Verifique se o Zipkin está rodando: `docker-compose ps zipkin`

## Licença

Projeto desenvolvido para fins educacionais - Desafio Go Expert.
