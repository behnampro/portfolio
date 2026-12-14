#!/bin/sh
set -eu

: "${PORTFOLIO_DATABASE_PASSWORD:?Set a portfolio database password}"
: "${BLOG_DATABASE_PASSWORD:?Set a blog database password}"

psql --username "$POSTGRES_USER" --dbname postgres --set=ON_ERROR_STOP=1 \
    --set=portfolio_password="$PORTFOLIO_DATABASE_PASSWORD" \
    --set=blog_password="$BLOG_DATABASE_PASSWORD" <<'SQL'
CREATE ROLE portfolio LOGIN PASSWORD :'portfolio_password';
CREATE ROLE blog LOGIN PASSWORD :'blog_password';
CREATE DATABASE portfolio OWNER portfolio;
CREATE DATABASE blog OWNER blog;
REVOKE CONNECT ON DATABASE portfolio FROM PUBLIC;
REVOKE CONNECT ON DATABASE blog FROM PUBLIC;
SQL
