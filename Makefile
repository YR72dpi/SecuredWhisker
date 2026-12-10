dev:
	@echo "\n\n\n=== Make sure you've done 'cp .env.example .env.dev' and edit it ! ===\n\n\n"
	sudo docker compose -f docker-compose.dev.yml --env-file .env.dev up --build

vapid:
	@openssl ecparam -name prime256v1 -genkey -noout -out vapid_private.pem
	@openssl ec -in vapid_private.pem -pubout -out vapid_public.pem 2>/dev/null
	@echo "VAPID_PRIVATE_KEY=$$(openssl ec -in vapid_private.pem -text -noout 2>/dev/null | awk '/priv:/{flag=1;next}/pub:/{flag=0}flag' | tr -d ' :\n' | tail -c 64)"
	@echo "VAPID_PUBLIC_KEY=$$(openssl ec -in vapid_private.pem -pubout -outform DER 2>/dev/null | tail -c 65 | base64 -w 0 | tr '+/' '-_' | tr -d '=')"
	@echo "Keys generated successfully."
	@rm vapid_private.pem
	@rm vapid_public.pem