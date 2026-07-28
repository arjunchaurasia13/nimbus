# Nimbus Runbook

Operational notes and "when X breaks, do Y." Grows as we hit real issues.

## Local infrastructure

Start Postgres (and future services):

```bash
docker compose up -d       # start
docker compose ps          # check health
docker compose down        # stop (add -v to also wipe the data volume)
```

Connection string (DSN) for local dev and tests:

```
postgres://nimbus:nimbus@localhost:5433/nimbus
```

Run the store integration tests (they skip if the DSN is unset):

```bash
NIMBUS_TEST_DSN="postgres://nimbus:nimbus@localhost:5433/nimbus" go test ./...
```

## Known issues

### Go connects to the wrong Postgres — `role "nimbus" does not exist`

**Symptom:** integration tests fail with `FATAL: role "nimbus" does not exist`
and/or `server refused TLS connection`, even though `docker exec ... psql`
works fine inside the container.

**Cause:** another Postgres (e.g. Homebrew `postgresql@14` or Postgres.app) is
already listening on `127.0.0.1:5432`. Our container binds `0.0.0.0:5432`, but
`localhost` resolves to loopback first, so Go reaches the *host* Postgres, which
has no `nimbus` role.

**Fix (chosen):** map the Nimbus container to host port **5433** instead
(`"5433:5432"` in `docker-compose.yml`) and use it in the DSN. This avoids
touching any existing local Postgres.

**Diagnose port owners:**

```bash
lsof -nP -iTCP:5432 -sTCP:LISTEN
docker compose ps            # shows the host:container port mapping
```
