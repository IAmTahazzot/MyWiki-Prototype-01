# MyWiki

The backend is a small Go HTTP API backed by PostgreSQL. Categories organize Markdown entries; entries can have an optional title, optional category, and hashtags.

## Run locally

1. Copy `.env.example` to `.env`.
2. Set `POSTGRES_PASSWORD` to a local password and `API_TOKEN` to a random value of at least 32 characters.
3. Start the database and API (the API container applies pending migrations before serving):

   ```sh
   docker compose up --build -d
   ```

4. Check readiness:

   ```sh
   curl http://localhost:8080/healthz
   ```

The protected API uses the `API_TOKEN` value from `.env` as a bearer token. Example:

```sh
curl -H "Authorization: Bearer $API_TOKEN" http://localhost:8080/api/v1/categories
```

The server also loads `.env` when run directly with Go. Its `DATABASE_URL` should use `localhost` when connecting from the host; Compose supplies the equivalent `db` hostname to the API container.

## API

All routes except `GET /healthz` require `Authorization: Bearer <API_TOKEN>`.

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` / `POST` | `/api/v1/categories` | List or create categories |
| `GET` / `PUT` / `DELETE` | `/api/v1/categories/{id}` | Read, replace name, or delete a category |
| `GET` / `POST` | `/api/v1/entries` | List/search or create entries |
| `GET` / `PUT` / `DELETE` | `/api/v1/entries/{id}` | Read, replace, or delete an entry |

Entry list query parameters: `q` searches title/body and tags, `tag` filters by hashtag, `category_id` filters by category, and `limit`/`offset` paginate (default 20, maximum limit 100). `sort=recent|category|tag` orders by last update, category name, or first alphabetical tag; `order=asc|desc` sets the direction. Defaults are recent/descending, category/ascending, and tag/ascending. Unassigned categories and entries without tags sort last. Tags are case-insensitive; send them with or without a leading `#`.

Use `GET /api/v1/entries/{id}` to fetch one entry, or `GET /api/v1/entries` to fetch the list. Category and tag filters can be combined with sorting, for example `/api/v1/entries?category_id=<uuid>&sort=tag`.

Example create entry:

```sh
curl -X POST http://localhost:8080/api/v1/entries \
  -H "Authorization: Bearer $API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Useful link","body":"https://example.com","tags":["resources","reading"]}'
```

## Migrations and tests

Migrations are versioned, embedded SQL files in `api/internal/migrations`. Compose applies pending `up` migrations when starting the API. To inspect or change the schema manually, use:

```sh
cd api
go run ./cmd/api migrate status
go run ./cmd/api migrate up
go run ./cmd/api migrate down
go test ./...
```

For a Neon database set `DATABASE_URL` to its connection string with `sslmode=require`. Keep `.env` private and never commit it.
