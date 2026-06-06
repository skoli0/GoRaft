# GoRaft

Straightforward implementation of Raft Consensus.

If you're come from [my Medium's blog](https://yusufs.medium.com/creating-distributed-kv-database-by-implementing-raft-consensus-using-golang-d0884eef2e28)
you should refer to this release version [v.0.0.1-alpha](https://github.com/yusufsyaifudin/raft-sample/releases/tag/v.0.0.1-alpha) or [browse the code here](https://github.com/yusufsyaifudin/raft-sample/tree/v.0.0.1-alpha).

## Why Another Example?

Copying statement from [another raft repo example](https://github.com/yongman/leto) that

> You can have better comprehension about how `raft protocol` works if you use it.

And, yes! This is another example of implementing Raft using BadgerDB.

## What the difference with another example repo?

Here I try to create the very basic example, where you can create multi leader server only by running it separately using different port.
Then, you can select one server as the Raft Leader and connect it manually using CURL or via Postman.
This will give you better understanding how to create Raft Cluster rather than another repo which already included `join` command via program's argument or config.

This example also show you how we can create the multiple server read with eventual consistency.
This means that we can read data from any server, but only can do writes and deletes operation through leader server.

## Quick Start (Docker or Podman)

The recommended workflow starts the **dashboard first** so you can watch the Raft algorithm and cluster formation from the beginning.

```bash
make dashboard      # local dashboard, detached — http://localhost:3000
make provision      # build images, start raft nodes (skips dashboard if already running)
make join-cluster   # join followers to node1 — watch roles change live
```

| Stage | What you see on the dashboard |
|-------|-------------------------------|
| After `make dashboard` | All nodes unreachable |
| After `make provision` | Five independent **Leaders** (each node bootstrapped alone) |
| After `make join-cluster` | One **Leader** (node1) and four **Followers** |

To tear down or start fresh:

```bash
make down             # stop compose services (local dashboard keeps running)
make dashboard-stop   # stop local dashboard
make reset-cluster    # stop containers and wipe persisted raft data
make clean            # full cleanup: containers, raft data, artifacts, images, local dashboard
```

### One-command alternative

If you skip `make dashboard`, `make provision` starts a **container** dashboard automatically when port 3000 is free:

```bash
make provision
open http://localhost:3000
make join-cluster
```

## Container Runtime

This project supports [Docker](https://www.docker.com/) and [Podman](https://podman.io/). The Makefile auto-detects whichever runtime is available — **Podman is preferred when both are installed**.

```bash
make provision CONTAINER_RUNTIME=docker
make provision CONTAINER_RUNTIME=podman
```

Images are built with `podman build` / `docker build` directly, then compose runs with `--no-build` to avoid credential-helper issues when Podman delegates to `docker-compose`.

### macOS Podman setup

Podman runs containers inside a lightweight Linux VM. Start it before any `make` target:

```bash
brew install podman        # if not installed
podman machine init --now  # first time only
podman machine start       # if the VM is stopped
podman info                # verify
```

### Compose services

| Service | HTTP (host) | Raft (host) | Internal raft port |
|---------|-------------|-------------|-------------------|
| node_1 | localhost:2221 | localhost:1111 | 1111 |
| node_2 | localhost:2222 | localhost:1112 | 1111 |
| node_3 | localhost:2223 | localhost:1113 | 1111 |
| node_4 | localhost:2224 | localhost:1114 | 1111 |
| node_5 | localhost:2225 | localhost:1115 | 1111 |
| dashboard | localhost:3000 | — | — |

## Makefile Reference

Run `make` or `make help` to list all targets.

| Target | Description |
|--------|-------------|
| `make help` | Print available targets and quick-start commands |
| `make dashboard` | Start **local** dashboard in background (idempotent; skips if already running) |
| `make dashboard-stop` | Stop the local background dashboard |
| `make dashboard-status` | Check whether dashboard is running (local or container) |
| `make provision` | Build images, ensure dashboard, start five raft nodes (detached) |
| `make up` | Same as `provision` but raft nodes run in the foreground |
| `make join-cluster` | Join node2–node5 to node1 via `scripts/join-cluster.sh` |
| `make start-container-dashboard` | Start only the container dashboard |
| `make release-dashboard-port` | Force-stop anything on port 3000 (local or container) |
| `make down` | Stop all compose services |
| `make reset-cluster` | `make down` + delete `node_*_data` directories |
| `make clean` | `make down` + stop local dashboard + delete data, `artifacts/`, and images |
| `make image` | Build the raft node container image |
| `make dashboard-image` | Build the dashboard container image |
| `make images` | Build both container images |
| `make build` | Compile raft + dashboard binaries into `artifacts/` |
| `make info` | List running raft containers |

Manual equivalent of `make provision` (with dashboard already running locally):

```bash
podman build -t ysf/raftsample -t localhost/ysf/raftsample .
podman build -t ysf/raftsample-dashboard -t localhost/ysf/raftsample-dashboard -f Dockerfile.dashboard .
make dashboard   # or: podman-compose up -d --no-build dashboard
podman-compose up -d --no-build node_1 node_2 node_3 node_4 node_5
```

On systems using Docker's compose plugin, replace `podman-compose` with `docker compose`.

## Dashboard

A web dashboard visualizes cluster topology, node roles (Leader / Follower / Candidate), log replication progress, and a short Raft algorithm reference. It polls each node's `/raft/stats` endpoint every two seconds.

### Two ways to run the dashboard

| Mode | Command | When to use |
|------|---------|-------------|
| **Local** (recommended) | `make dashboard` | Run separately before `make provision` to monitor from the start |
| **Container** | started by `make provision` | When port 3000 is free and no local dashboard is running |

`make provision` calls `ensure-dashboard`: if anything is already responding on port 3000, it **skips** starting the container dashboard. This lets you run the dashboard separately and keep it running across `make down` / `make provision` cycles.

`make dashboard` is **idempotent** — running it again prints "already running" without starting a duplicate.

### Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `DASHBOARD_PORT` | `3000` | Dashboard HTTP port |
| `DASHBOARD_NODES` | `node1:http://localhost:2221,...` (5 nodes) | Comma-separated `id:url` pairs |

The local dashboard defaults to host ports `2221`–`2225` so it can monitor a compose cluster without extra config:

```bash
make dashboard DASHBOARD_NODES="node1:http://localhost:2221,node2:http://localhost:2222,node3:http://localhost:2223"
```

### API endpoints

- `GET /` — dashboard UI
- `GET /api/cluster` — live stats polled from each node
- `GET /api/algorithm` — Raft algorithm reference data

### Troubleshooting port 3000

If `make provision` fails with `address already in use` on port 3000:

```bash
make dashboard-status          # see what is running
make release-dashboard-port    # force-stop local or container dashboard
make dashboard                 # or make provision
```

## How to run locally (without containers)

`git clone` this project or download prebuilt executable files in Release.

Start the dashboard first, then run servers in separate terminals:

```bash
make dashboard

SERVER_PORT=2221 RAFT_NODE_ID=node1 RAFT_PORT=1111 RAFT_VOL_DIR=node_1_data go run ysf/raftsample/cmd/api
SERVER_PORT=2222 RAFT_NODE_ID=node2 RAFT_PORT=1112 RAFT_VOL_DIR=node_2_data go run ysf/raftsample/cmd/api
SERVER_PORT=2223 RAFT_NODE_ID=node3 RAFT_PORT=1113 RAFT_VOL_DIR=node_3_data go run ysf/raftsample/cmd/api
```

Or using prebuilt executables from `make build`:

```bash
SERVER_PORT=2221 RAFT_NODE_ID=node1 RAFT_PORT=1111 RAFT_VOL_DIR=node_1_data ./artifacts/raftsample.osx
SERVER_PORT=2222 RAFT_NODE_ID=node2 RAFT_PORT=1112 RAFT_VOL_DIR=node_2_data ./artifacts/raftsample.osx
SERVER_PORT=2223 RAFT_NODE_ID=node3 RAFT_PORT=1113 RAFT_VOL_DIR=node_3_data ./artifacts/raftsample.osx
```

## Creating clusters

Every node bootstraps as a single-node cluster and reports **Leader** until followers are joined to a chosen leader. This is intentional — it demonstrates how manual cluster formation works.

### Local cluster (three nodes)

After starting the servers:

- http://localhost:2221 — raft on localhost:1111
- http://localhost:2222 — raft on localhost:1112
- http://localhost:2223 — raft on localhost:1113

Check `/raft/stats` on each — all will show `Leader`.

Pick http://localhost:2221 as the leader and register the others. The `node_id` must match each node's `RAFT_NODE_ID`. The `raft_address` must be reachable **from the leader process** (use `127.0.0.1` with each node's raft port):

```bash
curl -X POST http://localhost:2221/raft/join \
  -H 'Content-Type: application/json' \
  -d '{"node_id": "node2", "raft_address": "127.0.0.1:1112"}'

curl -X POST http://localhost:2221/raft/join \
  -H 'Content-Type: application/json' \
  -d '{"node_id": "node3", "raft_address": "127.0.0.1:1113"}'
```

After joining, verify on the dashboard or via `/raft/stats`:

- http://localhost:2221/raft/stats → **Leader**
- http://localhost:2222/raft/stats → **Follower**
- http://localhost:2223/raft/stats → **Follower**

### Compose cluster (five nodes)

```bash
make dashboard
make provision
make join-cluster
```

When using compose, `raft_address` must be reachable **from inside the leader container** on the compose network. Use **service names** and the **internal** raft port (`1111`), not host-mapped ports:

```bash
curl -X POST http://localhost:2221/raft/join \
  -H 'Content-Type: application/json' \
  -d '{"node_id": "node2", "raft_address": "node_2:1111"}'
```

| Correct (compose) | Wrong |
|-------------------|-------|
| `node_2:1111` | `127.0.0.1:1112` |
| `node_3:1111` | `10.88.0.1:1113` (bridge gateway) |
| `node_4:1111` | `localhost:1114` |

`make join-cluster` joins all five nodes automatically (`node_2:1111` through `node_5:1111`).

If a previous join attempt used wrong addresses, reset and try again:

```bash
make reset-cluster
make dashboard
make provision
make join-cluster
```

> **What happens when you join?**
>
> The join request sends `node_id` and `raft_address` to the leader's `/raft/join` endpoint.
> The leader calls `AddVoter` to add the node to the raft configuration, then replicates
> log entries to it. The follower receives AppendEntries RPCs, steps down from its solo
> leadership, and becomes a **Follower**.
>
> Join requests must go to the current leader. If the leader cannot reach the
> `raft_address` you provide, it will fail to maintain quorum and may show as
> **Candidate** while other nodes remain independent **Leaders**.

## Store, Get and Delete Data

As already mentioned before, this cluster will create a simple distributed KV storage with eventual consistency in read.
This means, all writes command (Store and Delete) **must** redirected to the Leader server, since the Leader server is the only one
that can do `Apply` in raft protocol. After doing Store and Delete, we can make sure that the Raft already committed the message to all Follower servers.

Then, in `Get` method in order to fetch data, we can use the internal database instead calling `raft.Apply`.
This makes all Get command can be targeted to any server, not only the Leader.

So, why we call it _eventual consistency in read_ while we can make sure that every after Store and Delete response returned it means that the raft already applied the logs to n quorum servers?

That is because while reading data directly in badgerDB we only use read transaction. From BadgerDB's Readme:

> You cannot perform any writes or deletes within this transaction. Badger ensures that you get a consistent view of the database within this closure. Any writes that happen elsewhere after the transaction has started, will not be seen by calls made within the closure.

To do store data, use this cURL (change `raft.leader.server` to the Leader HTTP address, in this example http://localhost:2221):

```curl
curl --location --request POST 'raft.leader.server/store' \
--header 'Content-Type: application/json' \
--data-raw '{
	"key": "key",
	"value": "value"
}'
```

To get data, use this (change `any.raft.server` to any HTTP address, it can be port 2221, 2222 or 2223):

```curl
curl --location --request GET 'any.raft.server/store/key'
```

To delete data, use this (change `raft.leader.server` to the Leader HTTP address, in this example http://localhost:2221):

```curl
curl --location --request DELETE 'raft.leader.server/store/key'
```
