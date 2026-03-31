include .env
export

# Запуск докера: make up s=user или просто make up
.PHONY: up
up:
	docker-compose up -d --build $(s)

# Использование: make migrate s=user a=up
.PHONY: migrate
migrate:
	@case "$(s)" in \
		auth) PORT=5432; PASS=$(POSTGRES_PASSWORD) ;; \
		user) PORT=5433; PASS=$(POSTGRES_PASSWORD) ;; \
		chat) PORT=5434; PASS=$(POSTGRES_PASSWORD) ;; \
		*) echo "Usage: make migrate s=[user|auth|chat] a=[up|down|force] arg=[number]"; exit 1 ;; \
	esac; \
	URL="postgresql://$(s)_service:$$PASS@localhost:$$PORT/$(s)_service?sslmode=disable"; \
	if [ "$(a)" = "force" ]; then \
		migrate -path ./schema/migrations/$(s) -database "$$URL" force $(arg); \
	else \
		migrate -path ./schema/migrations/$(s) -database "$$URL" $(a); \
	fi

# Генерация Proto: make proto s=chat
.PHONY: proto
proto:
	@PATH="$(PATH):$(shell go env GOPATH)/bin" \
	protoc --proto_path=. \
		--proto_path=./pkg/proto \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		./pkg/proto/$(s)/$(s).proto

# Генерация Swagger
.PHONY: swag
swag:
	swag init -dir ./cmd/api-gateway,internal/api-gateway/handler,pkg/models,pkg/proto,internal/user-service/handler,internal/chat-service/handler --parseInternal

# Полная очистка
.PHONY: down
down:
	docker-compose down
