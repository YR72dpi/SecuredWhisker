dev:
	@echo "\n\n\n=== Make sure you've done `mv .env.dev.example .env` and edit it ! ===\n\n\n"
	sudo docker compose -f docker-compose.dev.yml --env-file .env.dev up