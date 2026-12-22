[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=bdronneau_memoriesbox&metric=alert_status)](https://sonarcloud.io/summary/new_code?id=bdronneau_memoriesbox) [![CI](https://github.com/bdronneau/memoriesbox/actions/workflows/ci.yaml/badge.svg)](https://github.com/bdronneau/memoriesbox/actions/workflows/ci.yaml) ![Docker Pulls](https://img.shields.io/docker/pulls/bdronneau/memoriesbox) [![docker Build](https://github.com/bdronneau/memoriesbox/actions/workflows/docker.yaml/badge.svg)](https://github.com/bdronneau/memoriesbox/actions/workflows/docker.yaml)

# Memories box

This app store your memories in postgres backend.

## Configuration

This application used [ff](https://github.com/peterbourgon/ff/) in order to get configuration (prefix `MEMORIESBOX`).

Check [env_example](./.env_example) for main variables, or run the binary with `-h` to list every option.

## Development

### Dependencies

- [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/)
- [Migrate](https://github.com/golang-migrate/migrate) is used to follow update on schema database.
- [sqlc](https://sqlc.dev/) generates `pkg/db/queries` from `db/queries` and `db/migrations` (`make db-sqlc`).

`make init` installs Migrate and sqlc.

### Application dependencies

Copy `.env_example` to `.env` with your custom values, then start PostgreSQL and apply the migrations with docker compose:

```shell script
make deps-run
```

In order to revert the last migration you can run:

```shell script
docker compose -f docker-compose-dev.yml run --rm migrate down 1
```

### Usage

Run `make help` to have all targets with description

`make go-tests` needs PostgreSQL (it recreates the database `memoriesbox_test`), `make go-tests-dbless` does not.

## Deployment

The image `bdronneau/memoriesbox` listens on port `1080` and does not migrate the database by itself. Run the embedded `migrate` before each new version:

```shell script
docker run --rm --entrypoint migrate bdronneau/memoriesbox:<version> -database "${POSTGRESQL_URL}" -path /opt/migrations up
```

- `/probes/live` and `/probes/ready` (checks the database) are available for probes.
- `/version`, `/api/memories/count` and the probes do not need to be routed publicly.
- `MEMORIESBOX_DB_SSL=require` refuses a connection to PostgreSQL without TLS (default `prefer`).
- `MEMORIESBOX_DB_PASSWORD` is the raw password, special characters included. In `POSTGRESQL_URL` they must be percent-encoded.

### Security

Everyone shares one password, `MEMORIESBOX_AUTH_PASSWORD`. It is required and must have at least 16 characters: generate a random one, for example with `openssl rand -base64 24`.

- A login lasts 30 days, in a signed cookie. Changing the password ends every session.
- The application does not limit login attempts: do it in the proxy, on `POST /login`.
- `/login`, `/static/` and the probes are the only routes open without a session.
- The cookie is only sent over HTTPS. Chrome also accepts it on `http://localhost`.
- You can disable the interface to add a memory with `MEMORIESBOX_FEAT_ADD_MEMORY=false`

## Credits

- Usage of [Memory loss icons created by Good Ware - Flaticon](https://www.flaticon.com/free-icons/memory-loss)
- Usage of [bulma-templates instaAlbum](https://bulmatemplates.github.io/bulma-templates/templates/instaAlbum.html) by Jeremy Thomas
