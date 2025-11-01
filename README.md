# Students API

Small Go HTTP API for creating students and storing them in SQLite.

Quick start

1. Ensure `config/local.yaml` points to a DB path you want to use. By default it uses an absolute path:

```
storage_path: "/Users/apple/Downloads/Student-api/storage/storage.db"
http_server:
  address: "localhost:8083"
```

2. Run the server from the project root so relative imports and paths are predictable (recommended):

```bash
cd /Users/apple/Downloads/Student-api
go run ./cmd/students-api -config config/local.yaml
```

3. Create a student (example using curl):

```bash
curl -i -X POST http://localhost:8083/api/students \
  -H 'Content-Type: application/json' \
  -d '{"name":"Raj","email":"raj.kumarcse58@gmail.com","age":35}'
```

4. Inspect the DB (using sqlite3 CLI):

```bash
sqlite3 /Users/apple/Downloads/Student-api/storage/storage.db "SELECT id, name, email, age FROM students;"
```

Cleaning up duplicate DB files

If you previously ran the server from `cmd/students-api` you may have an extra DB at `cmd/students-api/storage/storage/db`. If that file is no longer needed, delete it:

```bash
rm ./cmd/students-api/storage/storage/db
```

Notes

- The server logs the DB path it is using at startup so you can confirm where data will be stored.
- If a port is already bound (address already in use), either stop the process using the port or edit `config/local.yaml` to pick a different port.
