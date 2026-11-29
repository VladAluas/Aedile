# Aedile

Aedile manages the local DataForge stack with Docker Compose. It starts PostgreSQL, MinIO, and OpenBao, runs Liquibase migrations, and launches Sisyphus batch jobs.

## Local setup

Install Docker with the Compose plugin. To build Aedile from source, use Go 1.26 and run these commands from the repository root:

```sh
mkdir -p "$HOME/.local/bin"
go build -o "$HOME/.local/bin/aedile" ./cmd/aedile
export PATH="$HOME/.local/bin:$PATH"
```

Run Aedile from the repository root so it can find `aedile.yaml` and `configs/platform.json`.

```sh
aedile init
aedile db migrate
aedile db seed
aedile run BATCH_CODE
```

Replace `BATCH_CODE` with a batch code defined in `configs/platform.json`. Initialization generates the Compose file and prepares the OpenBao-backed PostgreSQL credentials. Migrate creates the metadata schema, and seed loads the local platform configuration. Keep `.aedile/openbao/init.json` and `infrastructure/secrets/` private.

## Refresh the Compose images

From an initialized checkout, run:

```sh
aedile clean --images
docker compose -f infrastructure/docker-compose.yaml -p demo pull
aedile init
aedile db migrate
aedile run BATCH_CODE
```

Use the Compose file and project name from `aedile.yaml` if you change the defaults. The cleanup stops the project and removes its Compose images while retaining the named volumes. Run `aedile db seed` again if you want to apply changes from `configs/platform.json`.

`aedile clean --all` also deletes the PostgreSQL, MinIO, and OpenBao volumes. A fresh OpenBao instance needs fresh initialization credentials. If you deliberately reset the volumes, first arrange to securely archive the matching local OpenBao initialization file so it does not block the next initialization.

## What happens during a batch run

Aedile reads the ETL database credentials from OpenBao and passes the batch code to Sisyphus in a one-off Compose container. Compose can pull missing images and start the declared service dependencies. Pull the images ahead of time if you want downloads to happen during setup.
