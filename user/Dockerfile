# ...existing code...
FROM php:8.5.13-cli AS base

# Install dependencies
RUN apt-get update && apt-get install -y \
    git \
    unzip \
    libpq-dev \
    libcurl4-openssl-dev \
    libicu-dev \
    && docker-php-ext-install pdo pdo_pgsql curl intl

# Install Composer
COPY --from=composer:latest /usr/bin/composer /usr/bin/composer

# Set working directory
WORKDIR /app

# ---- Builder stage: install composer deps and save vendor to /opt/vendor ----
FROM base AS builder

COPY . ./

RUN mv .env.example .env

# Install PHP dependencies
RUN composer install --no-interaction --prefer-dist --optimize-autoloader

# Keep a copy of vendor for runtime copy to host-mounted volume
RUN mkdir -p /opt/vendor && cp -a /app/vendor /opt/vendor

# Générer un APP_SECRET aléatoire et l'injecter dans .env
RUN APP_SECRET=$(head -c 32 /dev/urandom | base64 | tr -dc 'a-zA-Z0-9' | head -c 64) && \
    sed -i "s/^APP_SECRET=.*/APP_SECRET=${APP_SECRET}/" .env

# ---- Final/runtime image ----
FROM base AS runner

WORKDIR /app

# Copy project files (source) and the saved vendor snapshot
COPY --from=builder /app /app
COPY --from=builder /opt/vendor /opt/vendor

# Expose port 8000 and start the server
EXPOSE 8000

# Keep original entrypoint, add a small wrapper to copy vendor to host if missing
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]
CMD ["php", "-S", "0.0.0.0:8000", "-t", "public"]
# ...existing code...