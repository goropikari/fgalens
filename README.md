# FGA Lens

FGA Lens is a Go web application for exploring OpenFGA authorization models and relationship tuples. It visualizes the latest model and tuples in a browser and provides basic Store, model, and tuple management.

> This project was developed through vibe coding: an iterative, conversational workflow with AI-assisted implementation and review.

[日本語版 / Japanese](README.ja.md)

## Features

- Visualize tuples and authorization-model relationships.
- Filter tuples by object, relation, and user.
- Run authorization checks and inspect relationship paths.
- List, create, select, and delete OpenFGA Stores.
- Create an Authorization Model from OpenFGA DSL.
- Add tuples individually or in batches using a JSON array.
- Delete individual tuples with confirmation.
- Export the graph as SVG or PNG.

## Requirements

- Go 1.26 or newer
- An OpenFGA API endpoint and authentication token

## Run

```sh
export OPENFGA_API_URL=https://api.openfga.example
export OPENFGA_AUTH_TOKEN=...
go run ./cmd/fgalens serve
```

`OPENFGA_STORE_ID` is optional. Store selection uses this order:

1. A valid Store selected in the browser session.
2. `OPENFGA_STORE_ID`.
3. The first Store returned by OpenFGA.

If no Store exists, the UI guides you to create one. The selected Store is kept in a session cookie and is not included in the URL.

The default listen address is `127.0.0.1:8080`:

```sh
OPENFGA_VISUALIZER_ADDR=127.0.0.1:9090 go run ./cmd/fgalens serve
go run ./cmd/fgalens serve --addr 127.0.0.1:9090
```

The `serve` subcommand is optional, so `go run ./cmd/fgalens` also works.

Open <http://127.0.0.1:8080> in a browser. Tuple searches accept `object`, `relation`, and `user` filters. A page contains up to 1,000 tuples; follow the link at the bottom for more results.

## Managing Stores, Models, and Tuples

The header contains a Store selector and Store creation button. Store names and IDs are shown together. Store deletion requires confirmation; deleting the selected Store switches to another available Store.

The page also contains collapsed management sections:

- **Model management** accepts the full OpenFGA DSL and immediately creates a new Authorization Model. A demo model is provided as the initial example.
- **Tuple management** supports one tuple at a time and a JSON array for batch writes:

  ```json
  [
    {
      "user": "user:alice",
      "relation": "viewer",
      "object": "document:report"
    }
  ]
  ```

Tuple operations require an Authorization Model. Existing tuples can be deleted from the tuple table.

## Docker

```sh
docker build -t fgalens .
docker run --rm -p 127.0.0.1:8080:8080 \
  -e OPENFGA_API_URL=https://api.openfga.example \
  -e OPENFGA_AUTH_TOKEN=... \
  fgalens
```

## Docker Compose Demo

The Compose setup starts OpenFGA, imports the demo model and tuples, and starts FGA Lens:

```sh
docker compose up --build -d
```

Open <http://127.0.0.1:8080>. The demo model and tuples are defined in [`demo/store.fga.yaml`](demo/store.fga.yaml). OpenFGA uses in-memory storage in this setup, so data is lost when the services stop.

Example checks:

- `user:alice` / `viewer` / `document:design` is allowed through a group userset and parent relationship.
- `user:alice` / `viewer` / `document:roadmap` is denied, with the reachable source and target regions shown separately.

Stop the demo and remove its data:

```sh
docker compose down -v
```

## Security

The OpenFGA token stays on the server and is never sent to the browser. FGA Lens does not provide user authentication or authorization; anyone who can access the application can manage Stores, models, and tuples. Protect it with a reverse proxy or another access-control layer before exposing it to an untrusted network.

## Development

```sh
make fmt
go test ./...
go vet ./...
```
