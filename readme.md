# backoffice-service

Author (organizer) auth & event management for WarTicket, split out of
`order-service`. Same hexagonal architecture: Go + Fiber + GORM + Redis + dig.

Owns: author register/login/refresh (JWT), event CRUD, event registration
form definitions. Listens on `:8081` by default.

`order-service` still keeps its own read-only copy of the event repository
(same `events`/`event_form_fields` tables) for ticket purchase/redeem, and
its own copy of the JWT-validating middleware — the two services must point
at the same Postgres database for now. See `../docs/PRD.md` §12 for the
follow-up needed to split the database properly.

## auth & event ownership
Accounts, login, refresh and logout live in `identity-service`
(`/identity/v1/auth/*`). This service only **verifies** its RS256 access tokens:
`JWT_PUBLIC_KEY_FILE` = identity's `keys/jwt_public.pem`, `JWT_KID` must match.

Every event has an owner (`events.author_id` = account id in identity). Authors
only see their own events; `admin` sees all. Events created before this change
have no owner and are visible to admins only until assigned:

```sql
UPDATE events SET author_id = <account id> WHERE id IN (...);
```

The old `/backoffice/v1/authors/{register,login,refresh}` endpoints are gone and
their `user_authors` accounts are not migrated (the table is kept): organizers
register again in identity-service.

## how to install
```
go mod tidy
```

## how to run
```
go run ./app
```

## migrations / seed
```
make migrate-up
SEED_AUTHOR_ID=<account id> make seed
```

## deploy (CI/CD)
`.github/workflows/ci-cd.yml`: every PR/push to `main` runs vet + build + test;
a push to `main` then builds static linux binaries, uploads them over SSH,
runs `migrate up`, restarts the systemd unit and checks `/health-check`
(rolls back to the previous release if it fails). See `deploy/remote-deploy.sh`.

GitHub repo secrets (Settings > Secrets and variables > Actions, or the
`production` environment):

| secret | value |
|---|---|
| `SSH_HOST` | server IP / hostname |
| `SSH_USER` | deploy user, e.g. `deploy` |
| `SSH_PORT` | optional, default `22` |
| `SSH_PRIVATE_KEY` | private key whose public key is in the server's `~/.ssh/authorized_keys` |
| `SSH_KNOWN_HOSTS` | output of `ssh-keyscan -p <port> <host>`, run from a trusted machine |

Optional repo variables: `DEPLOY_PATH` (default `/opt/backoffice-service`),
`DEPLOY_GOARCH` (default `amd64`), `HEALTH_URL`
(default `http://127.0.0.1:8081/health-check`).

One-time server setup (as root, user `deploy`):
```
mkdir -p /opt/backoffice-service/shared && chown -R deploy:deploy /opt/backoffice-service
# fill /opt/backoffice-service/shared/.env from .env.example
# copy identity-service's PUBLIC key to /opt/backoffice-service/shared/keys/jwt_public.pem;
# JWT_PUBLIC_KEY_FILE=keys/jwt_public.pem is relative to shared/
cp deploy/backoffice-service.service /etc/systemd/system/
systemctl daemon-reload && systemctl enable backoffice-service
echo 'deploy ALL=(root) NOPASSWD: /usr/bin/systemctl restart backoffice-service' > /etc/sudoers.d/backoffice-service
```

## Docker

Image berisi tiga binary statis: `/app` (server, default), `/migrate`, `/healthcheck`.
Konfigurasi dibaca dari environment, bukan dari file `.env` di dalam image.

```bash
docker build -t backoffice-service .
# dari Mac M-series untuk server x86:
docker buildx build --platform linux/amd64 -t backoffice-service .

# migrasi, sekali per rilis (jalankan sebelum start versi baru)
docker run --rm --env-file .env backoffice-service /migrate up

docker run -d --name backoffice-service --env-file .env -p 8081:8081 \
  -v "$PWD/keys/jwt_public.pem:/run/secrets/jwt_public.pem:ro" backoffice-service
```

- Di dalam container, `DB_HOST`, `REDIS_HOST`, dan `BACKOFFICE_BASE_URL` tidak boleh `localhost`; pakai nama host/service yang bisa dijangkau dari container.
- Public key JWT di-mount, tidak ikut image (`JWT_PUBLIC_KEY_FILE` default `/run/secrets/jwt_public.pem`).
- `HEALTHCHECK` memanggil `/health-check` lewat `/healthcheck` (image tanpa curl/shell).
