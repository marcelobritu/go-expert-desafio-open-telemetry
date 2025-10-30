.PHONY: help build up down logs test clean

help: ## Mostra esta mensagem de ajuda
	@echo "Comandos disponíveis:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Build dos containers Docker
	docker-compose build

up: ## Sobe os serviços
	docker-compose up -d

down: ## Para os serviços
	docker-compose down

logs: ## Mostra os logs dos serviços
	docker-compose logs -f

logs-a: ## Mostra os logs do Service A
	docker-compose logs -f service-a

logs-b: ## Mostra os logs do Service B
	docker-compose logs -f service-b

restart: ## Reinicia os serviços
	docker-compose restart

test: ## Executa teste de exemplo
	@echo "Testando Service A com CEP válido..."
	@curl -X POST http://localhost:8080 \
		-H "Content-Type: application/json" \
		-d '{"cep":"01310100"}' | jq .

test-invalid: ## Executa teste com CEP inválido
	@echo "Testando Service A com CEP inválido..."
	@curl -X POST http://localhost:8080 \
		-H "Content-Type: application/json" \
		-d '{"cep":"123"}' | jq .

test-notfound: ## Executa teste com CEP não encontrado
	@echo "Testando Service A com CEP não encontrado..."
	@curl -X POST http://localhost:8080 \
		-H "Content-Type: application/json" \
		-d '{"cep":"99999999"}' | jq .

clean: ## Remove todos os containers e volumes
	docker-compose down -v
	docker system prune -f

zipkin: ## Abre o Zipkin UI no navegador
	@echo "Abrindo Zipkin UI em http://localhost:9411"
	@xdg-open http://localhost:9411 2>/dev/null || open http://localhost:9411 2>/dev/null || echo "Acesse manualmente: http://localhost:9411"

