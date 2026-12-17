.PHONY: images up down test test-all
images:
	for l in go python javascript typescript; do docker build -t goforge-runtime-$$l runtimes/$$l; done
up: images
	docker compose up --build
down:
	docker compose down
test:
	go vet ./... && go test ./...
# Needs runtime images, Redis, and TEST_DATABASE_URL pointing at a DISPOSABLE database (it is wiped).
test-all:
	SANDBOX_TESTS=1 go test -count=1 -p 1 ./...
