# Food Ordering

A small Go and React application backed by PostgreSQL. The backend creates its
`orders` table on startup; Nginx serves the frontend and proxies `/api/...` to
the backend.

## Run with Docker Compose

From this directory, run:

```sh
docker compose up --build
```

Open [http://localhost:3000](http://localhost:3000). The page shows which
environment is serving it, lets you create orders, and lists saved orders.
Orders persist in the `postgres-data` Docker volume.

The local defaults set `SERVED_BY=local-pc` and use `foodapp` / `foodapp` for
the development database. To override them, create a `.env` file next to the
Compose file:

```sh
DB_USER=myuser
DB_PASSWORD=mypassword
DB_NAME=myorders
SERVED_BY=dev-box
```

Compose loads `.env` automatically. The frontend is available at port `3000`,
and the backend is available directly at `http://localhost:8080`. Useful
endpoints:

- `GET /health` — backend health status (through the frontend: `/api/health`)
- `GET /info` — serving environment (through the frontend: `/api/info`)
- `GET /orders` — list saved orders (through the frontend: `/api/orders`)
- `POST /orders` — create an order with `{"item":"burger","quantity":2}`

To stop the services, press `Ctrl+C`. To remove the database volume as well,
run `docker compose down -v`.
