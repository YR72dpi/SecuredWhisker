.PHONY: dev vapid app_secret

dev:
	@echo "\n\n\n=== Make sure you've done 'cp .env.example .env.dev' and edit it ! ===\n\n\n"
	sudo docker compose -f docker-compose.dev.yml --env-file .env.dev up --build

vapid:
	sudo apt-get install xxd -y
	clear
	@openssl ecparam -name prime256v1 -genkey -noout -out vapid_private.pem
	@openssl ec -in vapid_private.pem -pubout -out vapid_public.pem 2>/dev/null
	@echo "VAPID_PRIVATE_KEY=$$(openssl ec -in vapid_private.pem -text -noout 2>/dev/null | sed -n '/priv:/,/pub:/p' | sed '1d;$$d' | tr -d ' :\n' | xxd -r -p | base64 -w 0 | tr '+/' '-_' | tr -d '=')"
	@echo "VAPID_PUBLIC_KEY=$$(openssl ec -in vapid_private.pem -pubout -outform DER 2>/dev/null | tail -c 65 | base64 -w 0 | tr '+/' '-_' | tr -d '=')"
	@echo "Keys generated successfully."
	@rm -f vapid_private.pem vapid_public.pem

app_secret:
	@openssl rand -hex 16