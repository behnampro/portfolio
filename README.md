# behnaam.pro

This monorepo contains the Laravel Go portfolio for `behnaam.pro` and the blog for `behnaam.pro/blog`. The two apps release together by default and have separate application images, databases, and admin sessions.

[Project plan](PROJECT_PLAN.md)

## Local development

Install Go 1.27 or later and start Docker with Compose. Install Node.js if an app has a `package.json`.

```sh
docker compose -f deploy/compose.local.yaml up -d --wait
```

Run the following from the monorepo root. The databases are created on the first startup of the local PostgreSQL volume.

```sh
cd portfolio
export APP_ENV=local APP_URL=http://localhost:8000 SERVER_PORT=8000 SESSION_COOKIE=portfolio_session
export DATABASE_URL='postgres://portfolio:local-portfolio@127.0.0.1:5432/portfolio?sslmode=disable'
export APP_KEY="$(go run . key:generate --show)"
go run . migrate
go run .
```

In another terminal, launch the blog.

```sh
cd blog
export APP_ENV=local APP_URL=http://localhost:8001 SERVER_PORT=8001 SESSION_COOKIE=blog_session
export DATABASE_URL='postgres://blog:local-blog@127.0.0.1:5432/blog?sslmode=disable'
export APP_KEY="$(go run . key:generate --show)"
go run . migrate
go run .
```

Generate and retain one `APP_KEY` per app in its local environment file to preserve admin sessions across restarts. If an app has frontend build scripts, run `npm ci && npm run build` inside that app before starting it.

Open the [portfolio](http://localhost:8000), the [English blog](http://localhost:8001/en), or the [Persian blog](http://localhost:8001/fa). The blog root opens the English edition. Run `go test ./...` from each app directory.

From `blog/`, run `go run . admin:create` to create an editor account, then sign in at [blog admin](http://localhost:8001/admin). Choose English or Persian when editing a post and select its counterpart in the Translation field to link the two editions.

## VPS setup

1. Install Docker with Compose, Caddy, `curl`, and `flock` on the Linux VPS. Make the deployment root `/srv/behnaam` writable by a dedicated SSH deployment account that can access Docker. Point the `behnaam.pro` A record at the VPS. Add an AAAA record only when you can serve traffic over IPv6.
2. Use the existing host reverse proxy or install Caddy on a fresh server. For Caddy, install [the site definitions](deploy/caddy/behnaam.caddy) under `/etc/caddy/sites.d/`, add `import sites.d/*.caddy` to the main Caddyfile, then validate and reload. Keep ports 80 and 443 open for HTTPS and certificate issuance, and use the standard persistent Caddy data directory. Additional domains can use their own site file and an unused loopback upstream port.
3. Use [the environment templates](deploy/config.example) to create the three files under `/srv/behnaam/config`. Set file permissions to `0600`. Use a unique random password for each PostgreSQL role and match the corresponding application connection URL. A hex password avoids URL-encoding issues. Generate a separate persistent key for each app with `printf 'base64:%s\n' "$(openssl rand -base64 32)"`. PostgreSQL listens on the Docker network and both application ports bind to the host loopback interface.
4. In GitHub, create a `production` environment that accepts deployments from `main`. Set its variables `VPS_HOST` and `VPS_USER`, plus `VPS_DEPLOY_ROOT` and `VPS_SSH_PORT` when they differ from `/srv/behnaam` and `22`. Add `VPS_SSH_PRIVATE_KEY` and `VPS_SSH_KNOWN_HOSTS` as environment secrets. Verify the VPS host key fingerprint before saving its known-hosts line. Set the repository variable `VPS_PLATFORM` for ARM64 or another supported target. The default is `linux/amd64`. The workflow authenticates GHCR pulls with its short-lived GitHub token.
5. To deploy at a temporary address, set `VPS_DEPLOY_MODE=preview` and set `VPS_PUBLIC_HEALTH_URLS` to the space-separated preview health URLs in the `production` environment. Use `/healthz` for the portfolio and `/blog/healthz` for the blog. Keep both temporary `APP_URL` values and the portfolio’s `BLOG_URL` in `/srv/behnaam/bootstrap/compose.preview.yaml`. Route `/blog` and `/blog/*` to `127.0.0.1:18081` and other paths to `127.0.0.1:18080`. Clear the two variables and activate the domain’s proxy configuration when both production HTTPS endpoints are ready for release verification.

```sh
sudo caddy validate --config /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

## Release and recovery

Pull requests validate every app. Pushes to `main` also publish images to GHCR and submit an SSH deployment after validation. The VPS pulls the selected images by digest, runs migrations, updates containers, and checks container readiness and the public health URLs. The release script records the healthy version in `/srv/behnaam/state/current.env` and uses it to recover from failed releases.

Keep migrations compatible with the previous app release through the rollback window. Releasing an older image keeps the current database schema. For schema recovery, use a verified database backup with the appropriate migration recovery plan.

Configure an off-server restic repository and key on the VPS. Set `RESTIC_REPOSITORY` and `RESTIC_PASSWORD_FILE`, plus any credentials for the remote backend. Test the job with the following command and schedule it under the deploy account.

```sh
root=/srv/behnaam
commit=$(sed -n 's/^RELEASE_SHA=//p' "$root/state/current.env")
bash "$root/releases/$commit/backup.sh" "$root"
```

Restore a snapshot with `restic restore latest --tag behnaam --target /path/to/restore`. Use a disposable PostgreSQL instance and storage volumes to verify the two dumps and media archives before relying on them for recovery.
