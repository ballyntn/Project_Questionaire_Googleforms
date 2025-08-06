# googleform2

Mini REST API built with Echo and `pgx` that receives Google Form-like submissions, normalises optional answers, and stores them in a PostgreSQL table named `forms`. The service also exposes multiple read endpoints for retrieving submissions by different filters (user, form ID, patient, specific answers, etc.).

> **Security note:** database credentials are now loaded via environment variables such as `DB_HOST`, `DB_USER`, and `DB_PASSWORD`. Configure them locally (or within your secret manager) before running the service.

## Project structure

- `main.go` – bootstrap (config, DB pool, server lifecycle)
- `internal/config` – lightweight `.env` loader and strongly typed config
- `internal/database` – pgx pool factory
- `internal/handlers` – Echo handlers backed by the shared pool
- `models/` – data structures exchanged with the database and HTTP layer
- `Dockerfile` – multi-stage build that compiles the API into a static binary

## Requirements

- Go 1.24.x (matches `go.mod`)
- Running PostgreSQL instance (SSL enabled in the current configuration)
- `make` (optional, only if you add helper targets)

## Local development

1. Install dependencies:
   ```bash
   go mod download
   ```
2. Copy the environment template and adjust values:
   ```bash
   cp app.env.example app.env
   # edit app.env with your credentials
   ```
   > The loader automatically reads `app.env.local`, `app.env`, `.env.local`, and `.env` (in that order) if the files exist. Process-level environment variables override file values.
3. Run the API:
   ```bash
   go run ./...
   ```
4. The server listens on `:1112` for all Echo routes.

## Docker

Build and run the containerised version (binary is produced in the builder stage, exposed port matches the Go HTTP server that Echo starts):

```bash
docker build -t googleform2 .
docker run --rm -p 1112:1112 -e DB_HOST=... -e DB_USER=... googleform2
```

## API reference

All responses are JSON unless noted otherwise.

| Method | Path | Description |
| --- | --- | --- |
| `GET /` | Return every row in `forms` (ordered by `form_id`) |
| `POST /form` | Insert a submission; optional `*_b` answers and metadata default to `"-"` |
| `GET /:id` | Filter by `user_id` |
| `GET /form/:formid` | Filter by `form_id` |
| `GET /form/:formid/:id` | Filter by both `form_id` and `user_id` |
| `GET /:id/:patientid` | Filter by user + patient |
| `GET /:id/answer5a/:answer5a` | Filter by user + `question5a_answer` |
| `GET /:id/answer5b/:answer5b` | Filter by user + `question5b_answer` |

> The answer routes were moved under `/answer5[a|b]/...` to avoid the previous path conflicts with `/:id`.

### Sample payload

```json
{
  "user_id": "u-123",
  "patient_id": "p-999",
  "patient_name": "John Doe",
  "question1_answer": "Yes",
  "question2_answer": "No",
  "question3_answer": "Sometimes",
  "...": "...",
  "question20b_answer": "-",
  "timestamp": "2025-11-24T08:30:00Z",
  "comment": "Follow-up needed"
}
```

### Insert behaviour

If a `*_b` field (questions 5–20), `timestamp`, or `comment` arrives empty, the handler replaces it with the configured `DEFAULT_EMPTY_VALUE` (defaults to `"-"`) before persisting. This prevents `NULL` insert errors when the column is defined as `NOT NULL`.

## Testing and verification

- Smoke-test the insert path with `curl` or Postman against `/form`
- Validate the read endpoints after seeding data
- Run `go test ./...` (once unit tests are added)

## Next steps / ideas

- Replace duplicated DB connection snippets with a helper
- Load DB credentials from env vars (or Vault/Secrets Manager) ✅
- Add migrations for the `forms` table via `golang-migrate`
- Write request/response tests leveraging Echo’s test utilities


