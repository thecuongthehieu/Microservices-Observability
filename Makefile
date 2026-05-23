.PHONY: up down logs build ps clean

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

build:
	docker compose build

ps:
	docker compose ps

clean:
	docker compose down -v --remove-orphans
