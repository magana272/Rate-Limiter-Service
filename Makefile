## up: build and start docker compose services
.PHONY: up
up:
	docker compose up -d --build --remove-orphans --force-recreate

## down: stop docker compose services
.PHONY: down
down:
	docker compose down

## test: run load tests in container (avoids Windows TCP port limits)
.PHONY: test
test:
	mkdir -p results
	docker compose run --rm loadtest
	@echo "Results in ./results/"