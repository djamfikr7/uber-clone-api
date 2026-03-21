# Makefile for Uber Clone Project

.PHONY: setup up down restart logs ps clean help

# Default target
help:
	@echo "Usage:"
	@echo "  make setup     - Initialize the project"
	@echo "  make up        - Start local infrastructure"
	@echo "  make down      - Stop local infrastructure"
	@echo "  make restart   - Restart local infrastructure"
	@echo "  make logs      - View logs of all services"
	@echo "  make ps        - List all running services"
	@echo "  make clean     - Stop services and remove volumes"

# Project setup
setup:
	@echo "Setting up development environment..."
	@mkdir -p infrastructure/prometheus
	@if [ ! -f infrastructure/prometheus/prometheus.yml ]; then \
		echo "global:" > infrastructure/prometheus/prometheus.yml; \
		echo "  scrape_interval: 15s" >> infrastructure/prometheus/prometheus.yml; \
		echo "scrape_configs:" >> infrastructure/prometheus/prometheus.yml; \
		echo "  - job_name: 'prometheus'" >> infrastructure/prometheus/prometheus.yml; \
		echo "    static_configs:" >> infrastructure/prometheus/prometheus.yml; \
		echo "      - targets: ['localhost:9090']" >> infrastructure/prometheus/prometheus.yml; \
	fi
	@echo "Setup complete. Run 'make up' to start the infrastructure."

# Infrastructure management
up:
	docker-compose up -d

down:
	docker-compose down

restart:
	docker-compose restart

logs:
	docker-compose logs -f

ps:
	docker-compose ps

clean:
	docker-compose down -v
