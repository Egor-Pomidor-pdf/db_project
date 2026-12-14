# Repository Guidelines

## Project Structure & Module Organization

The Go 1.25 workspace includes `identity-service/` for authentication and user profiles, `order-service/` for orders and payment events, `analytic-service/` for analytics, and `common/` for shared event types. Services start in `cmd/` and keep implementation under `internal/`. Keep HTTP handlers thin, put use cases in `internal/application/`, and place database and Kafka adapters in `internal/infrastructure/`. Keep changes to shared event types compatible with existing consumers.

The React/Vite Identity client lives in `identity-service-frontend/src/`. Find Docker Compose infrastructure in `infra/`, the reverse proxy in `traefikV3/`, Kubernetes manifests in `k8s/`, and supporting diagrams and notes in `docs/`.

## Build, Test, and Development Commands

- Run `go build ./identity-service/... ./order-service/... ./analytic-service/... ./common/...` from the root to build all workspace modules.
- Run `go test ./identity-service/... ./order-service/... ./analytic-service/... ./common/...` from the root, or `go test ./...` from an individual module.
- Run `go run ./cmd` from the service directory after starting its dependencies. Use the service's configuration docs and local environment overrides. Keep credentials out of commits.
- Configure `identity-service/.env` from its example, then run `make up` to start Identity, Order, and their dependencies.
- From `identity-service-frontend/`, run `npm install` and `npm run dev` for local development. Run `npm run build` to check the production bundle.

## Coding Style & Testing

Format Go changes with `gofmt` and use short, lowercase package names. Keep React component filenames in PascalCase, such as `App.jsx`, and match the surrounding JavaScript and CSS indentation. Place Go tests next to the code in `*_test.go` files and name them `TestBehavior`. Use the standard `testing` package and run `go test -cover ./...` within a module to inspect coverage.

## Commits & Pull Requests

Use short, imperative commit subjects and keep each commit focused. Describe the behavior change and verification in the pull request, link any relevant issue, and include screenshots for visible frontend changes.
