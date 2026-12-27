# Idea Scorer

Two local Go services for practicing HTTP and gRPC:

- **Gateway** serves `POST /ideas/score` and `GET /criteria` over HTTP, then calls Scorer over gRPC.
- **Scorer** serves the gRPC contract in `proto/scorer/v1/scorer.proto`, logs received scoring requests, validates inputs, calculates the score, and returns criteria.

## Generate the gRPC code

Install `protoc`, `protoc-gen-go`, and `protoc-gen-go-grpc`, then run from the repository root:

```sh
mkdir -p gen
protoc --proto_path=proto \
  --go_out=gen --go_opt=module=grpc \
  --go-grpc_out=gen --go-grpc_opt=module=grpc \
  proto/scorer/v1/scorer.proto
```

## Run locally

Start Scorer in one terminal:

```sh
go run ./cmd/scorer
```

Start Gateway in another terminal:

```sh
go run ./cmd/gateway
```

Defaults are `localhost:50051` for Scorer and `:8080` for Gateway. Override them with `SCORER_ADDR` and `GATEWAY_ADDR`.

Example requests:

```sh
curl -i -X POST http://localhost:8080/ideas/score \
  -H 'Content-Type: application/json' \
  -d '{"title":"Improve onboarding","reach":8,"effort":4}'

curl -i http://localhost:8080/criteria
```
