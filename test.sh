#!/bin/bash

# Script de teste para o sistema de temperatura por CEP

echo "=========================================="
echo "Testes do Sistema de Temperatura por CEP"
echo "=========================================="
echo ""

# Cores para output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Teste 1: CEP Válido (Avenida Paulista, São Paulo)
echo -e "${YELLOW}Teste 1: CEP Válido (01310100 - Av. Paulista, São Paulo)${NC}"
echo "Requisição: POST http://localhost:8080"
echo '{"cep":"01310100"}'
echo ""
response=$(curl -s -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep":"01310100"}')
echo "Resposta:"
echo "$response" | jq . 2>/dev/null || echo "$response"
echo ""
echo "=========================================="
echo ""
sleep 2

# Teste 2: CEP Válido (Rio de Janeiro)
echo -e "${YELLOW}Teste 2: CEP Válido (20040020 - Centro, Rio de Janeiro)${NC}"
echo "Requisição: POST http://localhost:8080"
echo '{"cep":"20040020"}'
echo ""
response=$(curl -s -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep":"20040020"}')
echo "Resposta:"
echo "$response" | jq . 2>/dev/null || echo "$response"
echo ""
echo "=========================================="
echo ""
sleep 2

# Teste 3: CEP Inválido (menos de 8 dígitos)
echo -e "${YELLOW}Teste 3: CEP Inválido (formato incorreto - 123)${NC}"
echo "Requisição: POST http://localhost:8080"
echo '{"cep":"123"}'
echo ""
response=$(curl -s -w "\nHTTP Status: %{http_code}" -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep":"123"}')
echo "Resposta:"
echo "$response" | head -n -1 | jq . 2>/dev/null || echo "$response"
status=$(echo "$response" | tail -n 1)
echo "$status"
echo ""
echo "=========================================="
echo ""
sleep 2

# Teste 4: CEP Inválido (mais de 8 dígitos)
echo -e "${YELLOW}Teste 4: CEP Inválido (formato incorreto - 123456789)${NC}"
echo "Requisição: POST http://localhost:8080"
echo '{"cep":"123456789"}'
echo ""
response=$(curl -s -w "\nHTTP Status: %{http_code}" -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep":"123456789"}')
echo "Resposta:"
echo "$response" | head -n -1 | jq . 2>/dev/null || echo "$response"
status=$(echo "$response" | tail -n 1)
echo "$status"
echo ""
echo "=========================================="
echo ""
sleep 2

# Teste 5: CEP Não Encontrado
echo -e "${YELLOW}Teste 5: CEP Não Encontrado (99999999)${NC}"
echo "Requisição: POST http://localhost:8080"
echo '{"cep":"99999999"}'
echo ""
response=$(curl -s -w "\nHTTP Status: %{http_code}" -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep":"99999999"}')
echo "Resposta:"
echo "$response" | head -n -1 | jq . 2>/dev/null || echo "$response"
status=$(echo "$response" | tail -n 1)
echo "$status"
echo ""
echo "=========================================="
echo ""
sleep 2

# Teste 6: CEP Inválido (com caracteres não numéricos)
echo -e "${YELLOW}Teste 6: CEP Inválido (com letras - abcd1234)${NC}"
echo "Requisição: POST http://localhost:8080"
echo '{"cep":"abcd1234"}'
echo ""
response=$(curl -s -w "\nHTTP Status: %{http_code}" -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep":"abcd1234"}')
echo "Resposta:"
echo "$response" | head -n -1 | jq . 2>/dev/null || echo "$response"
status=$(echo "$response" | tail -n 1)
echo "$status"
echo ""
echo "=========================================="
echo ""

# Informações finais
echo -e "${GREEN}Testes concluídos!${NC}"
echo ""
echo -e "${YELLOW}Para visualizar os traces no Zipkin:${NC}"
echo "Acesse: http://localhost:9411"
echo ""
echo -e "${YELLOW}Para ver os logs dos serviços:${NC}"
echo "docker-compose logs -f service-a"
echo "docker-compose logs -f service-b"
echo ""

