# SQL

| Folder        | Description                                                                                                                                                          |
| :------------ | :------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `/migrations` | Contains SQL migration files that define and update the database schema. Each migration is versioned and applied sequentially to maintain database consistency.      |
| `/queries`    | Stores SQL query files used by the API & Workflow Engine for all database operations. These are organized by entity type and provide reusable database interactions. |

## Database Migrations

SQL migrations are codegenerated from a single `schema.sql` file using [Atlas](https://atlasgo.io/). This lets us understand our final table state _and_ make changes to the database without taking the database down. If you don't understand SQL migrations, I highly recommend you look it up.

### Editing schema.sql

First, make your changes to `sql/schema.sql`. It describes our finalized table state. Once you do that, run:

```bash
atlas migrate diff <your_change_name> --dir "file://sql/migrations" --to "file://sql/schema.sql" --dev-url "docker://postgres/16/dev?search_path=public"
```

where `<your_change_name>` will be the filename of the migration file that Atlas generates.

## Code Generation

To make queries against our database, we write queries in SQL and codegen Python and Go code with [SQLC](https://sqlc.dev/). The `sql/migrations` folder is the single source of truth for the database and everything works around it.

`sqlc` parses the schemas from all our migrations and generates everything you need. It also lets us have type safety on our code and everything is synced with our DB state, so we don't have to manually update our Golang and Python models separately.

- `gen`: Gitignored, stores all models and code (see [routes/projects.go](routes/projects.go)) for an example
- `sql/queries`: All queries our data model supports

Run `sqlc generate` in the appropriate folder (`api/`, `cron/`, `workflow/`, etc) to regenerate models in case you change a query.

**Generated code is not committed**.