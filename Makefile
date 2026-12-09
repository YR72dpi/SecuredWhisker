dev:
	echo "=== Make sure you doen 'mv .env.dev.example .env' and edit it ! ==="
	sudo docker compose -f docker-compose.dev.yml --env-file .env.dev up