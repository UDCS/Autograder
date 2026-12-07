# Autograder

Autograder is a classroom programming platform. Instructors create assignments and test cases, students write and submit code in the browser, and an isolated Docker worker grades Python, C, Java, and Racket submissions.

## Project layout

- `web/` — React and TypeScript frontend, built with Vite
- `handler/` — Echo HTTP routes and request/response handling
- `service/` — application logic and authorization
- `repository/` — PostgreSQL access
- `models/` — shared data structures
- `db/migrations/` — Goose database migrations
- `grader/` — the Python grading worker and its Docker image

The backend follows a three-layer structure: handlers parse HTTP requests, services enforce business rules, and the repository reads and writes PostgreSQL. The Go server also serves the compiled frontend.

For endpoint-level details, see the [API reference](docs/api.md).

## Prerequisites

Install these tools before starting:

- [Git](https://git-scm.com/downloads)
- [Go](https://go.dev/dl/) 1.23 or later
- [Node.js](https://nodejs.org/) and [Yarn](https://yarnpkg.com/)
- [PostgreSQL](https://www.postgresql.org/download/)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/) on Windows/macOS, or Docker Engine on Linux
- [Air](https://github.com/air-verse/air) for Go live reload
- [Goose](https://github.com/pressly/goose) for database migrations
- A Bash-compatible shell for the provided `.sh` scripts (macOS/Linux, WSL, or Git Bash)

Install the Go development tools and Yarn:

```sh
go install github.com/air-verse/air@latest
go install github.com/pressly/goose/v3/cmd/goose@latest
npm install --global yarn
```

Make sure the Go binary directory (normally `$HOME/go/bin`) is on `PATH`. Verify the main tools:

```sh
go version
node --version
yarn --version
goose --version
air -v
docker version
psql --version
```

`docker version` must show both a client and a server. If it only shows the client or reports that it cannot connect to the daemon, start Docker Desktop or the Docker service before continuing.

## Local development setup

### 1. Install dependencies

From the repository root:

```sh
go mod download
cd web
yarn install
cd ..
```

### 2. Create and configure PostgreSQL

Start PostgreSQL and create a database named `autograder`. The checked-in development configuration expects a local user named `postgres` with password `postgres` on port `5432`.

```sh
createdb -U postgres autograder
```

If `createdb` is unavailable, use `psql`:

```sql
CREATE DATABASE autograder;
```

Update the `db` section of `config.yaml` if your local host, port, username, password, database name, or SSL setting differs. The checked-in credentials are for local development only; do not reuse them in a deployed environment.

### 3. Load the development environment

The checked-in `.envrc` configures Goose and the database URL used by grader containers. If you use `direnv`:

```sh
direnv allow
```

Otherwise, load it in each Bash session that starts the backend or runs migrations:

```sh
source .envrc
```

Important variables are:

| Variable | Purpose |
| --- | --- |
| `GOOSE_DRIVER` | Selects the PostgreSQL Goose driver |
| `GOOSE_MIGRATION_DIR` | Points Goose to `db/migrations` |
| `GOOSE_DBSTRING` | Connects Goose to the host database |
| `DOCKER_DBSTRING` | Connects the Docker grading worker back to the host database |

The application reads its normal database settings from `config.yaml`. The grader cannot use `localhost` for a database on the host because `localhost` inside a container means the container itself. The development `DOCKER_DBSTRING` therefore uses `host.docker.internal`; the backend adds the required host mapping when it starts a worker.

### 4. Run migrations

From the repository root, with the environment loaded:

```sh
goose up
goose status
```

### 5. Build the grader image

Docker is required during normal development, not just deployment. When a submission or instructor solution test is started, the Go service runs a short-lived container from the local image named `autograder-grader`.

For the initial build, use:

```sh
docker build -t autograder-grader ./grader
docker image inspect autograder-grader
```

The first build can take several minutes: the image builds `nsjail` and installs Python, GCC, Java, and Racket. It also needs network access and several gigabytes of free Docker storage.

Rebuild the image after changing `grader/Dockerfile` or `grader/grader.py`.

The repository also contains `buildgrader.sh`, but it is intended as a clean rebuild helper. It forcibly removes existing `autograder-grader` images and prunes unused image data before/after building, so read it before running it. It also requires a Unix-like shell and standard Unix utilities.

### 6. Configure email when needed

Invitation and password-reset flows send mail through Gmail SMTP and require `EMAIL` and `PASS`. `dev.sh` loads them from `emailrc` when that file exists. Do not commit working credentials.

The server can start without working email credentials, but it cannot deliver invitations or password-reset links. You can also change `auth.admins` in `config.yaml` to the development administrator addresses that should be invited at startup. `BASE_URL` defaults to `http://localhost:8080` and controls links sent in email.

### 7. Start the application

The convenience script starts the frontend watcher and the Air backend watcher:

```sh
./dev.sh
```

It requires a Bash-compatible shell. To run the processes separately, use two terminals from the repository root:

```sh
cd web
yarn dev
```

```sh
air
```

Open <http://localhost:8080/>. Vite writes the frontend to `web/dist`, and the Go server serves those files.

On native Windows, `.air.toml` may need `./tmp/main.exe` for both `build.cmd` output and the configured binary path. Git Bash or WSL is recommended for the existing shell scripts.

### 8. Verify grading end to end

Confirm the image and database connection before debugging application code:

```sh
docker image inspect autograder-grader
docker run --rm --entrypoint python autograder-grader --version
```

The second command verifies that Docker can start a process from the worker image without requiring an existing submission. For a complete check:

1. Sign in to the application.
2. Open a question with test cases.
3. Submit a small program, or run an instructor solution test.
4. Confirm that the status leaves `running` and displays results.
5. Check backend logs for the grader container's output if it fails.

`testgrader.sh` is a lower-level helper for grading an existing submission ID. Replace its sample ID with a real database submission before using it.

## Platform notes

### macOS

Docker Desktop must be open before starting the backend. PostgreSQL may be installed with the official installer or Homebrew. If installed with Homebrew, start it with `brew services start postgresql`.

### Linux

Start PostgreSQL and Docker using the service manager for your distribution. Your user may need permission to access the Docker socket; follow Docker's post-installation instructions instead of running the entire application as root.

### Windows and WSL

Docker Desktop with the WSL 2 backend is the simplest supported arrangement. Enable integration for the WSL distribution where the repository is checked out. Run the shell scripts from WSL or Git Bash, not PowerShell.

If using native Windows tools, set the same variables shown in `.envrc` in the PowerShell session and account for `.exe` paths in `.air.toml`. Do not change the machine-wide PowerShell execution policy merely to run this project.

## Troubleshooting

| Symptom | Checks |
| --- | --- |
| `goose` cannot connect | Confirm PostgreSQL is running, `autograder` exists, and `GOOSE_DBSTRING` matches the host database. |
| The backend cannot connect | Compare `config.yaml` with the PostgreSQL host, port, credentials, and database. |
| Tables or columns are missing | Run `goose status`, then `goose up`. |
| `air`, `goose`, or another Go tool is not found | Add the Go binary directory (`go env GOPATH` plus `/bin`) to `PATH`. |
| The page is missing or stale | Keep `yarn dev` running and check that `web/dist` was rebuilt without TypeScript errors. |
| Port `8080` is in use | Stop the other process or change `server.port` in `config.yaml`. |
| Docker cannot connect to the daemon | Start Docker Desktop/Docker Engine and retry `docker version`. |
| Docker reports that `autograder-grader` is missing | Run `docker build -t autograder-grader ./grader`. |
| A submission stays `running` or becomes `failed` immediately | Check backend logs, confirm Docker can start containers, and verify `DOCKER_DBSTRING` is loaded. |
| The grader cannot reach PostgreSQL | Check the database port and credentials in `DOCKER_DBSTRING`; retain `host.docker.internal` for the host address. |
| Invitation or reset email fails | Set `EMAIL` and `PASS` in an untracked/local `emailrc` and confirm the SMTP account permits the login method. |

## Tests and checks

Run backend checks from the repository root:

```sh
go test ./...
go vet ./...
```

Run frontend checks from `web/`:

```sh
yarn build
yarn lint
yarn test
```

## Production builds

Build the frontend before compiling the Go server so `web/dist` is present:

```sh
cd web
yarn build
cd ..
go build -o autograder .
```

For Windows, use an `.exe` output name. For cross-compilation, set `GOOS` and `GOARCH` to the target platform.

Before deployment, use production PostgreSQL credentials, set a long random `auth.jwt.secret`, restrict CORS appropriately, configure HTTPS and secure email credentials, and build/deploy the grader image for the environment. The checked-in `config.yaml` is a development configuration.

## API documentation

The complete HTTP API reference, including authentication, roles, payloads, responses, and examples, is in [`docs/api.md`](docs/api.md). The route declarations in `handler/router.go` are the implementation source of truth.
