.PHONY: run build test migrate studio build-studio test-studio test-apps

# Avvia il server caricando le variabili da .env
run:
	export $(shell cat .env | xargs) && go run ./cmd/server/main.go

# Avvia lo Studio (apps/studio): tutti gli strumenti in un'unica applicazione;
# l'API va avviata a parte
studio:
	export $(shell cat .env | xargs) && cd apps/studio && \
	STUDIO_API_URL=$${STUDIO_API_URL:-http://localhost:$${SERVER_PORT:-8083}} go run .

# Compila lo Studio
build-studio:
	cd apps/studio && go build -o ../../bin/studio .

# Esegui i test dello Studio
test-studio:
	cd apps/studio && go test ./...

# Compila il binario
build:
	go build -o bin/server ./cmd/server/main.go

# Esegui tutti i test (le app di apps/ sono moduli a parte: vedi test-apps)
test:
	go test ./...

# Esegui i test delle app (modulo condiviso e Studio)
test-apps:
	cd apps/condiviso && go test ./...
	cd apps/studio && go test ./...

# Esegui i test con coverage
test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out

# Esegui solo i test di integrazione (richiede DB attivo)
test-integration:
	export $(shell cat .env | xargs) && \
	TEST_DATABASE_URL="postgres://$$DB_USER:$$DB_PASSWORD@$$DB_HOST:$$DB_PORT/$$DB_NAME?sslmode=$$DB_SSLMODE" \
	go test ./internal/oggetti/persistence/...

# Applica le migration al DB locale
migrate:
	export $(shell cat .env | xargs) && \
	psql "postgres://$$DB_USER:$$DB_PASSWORD@$$DB_HOST:$$DB_PORT/$$DB_NAME" \
	-f db/migrations/001_create_oggetti.sql