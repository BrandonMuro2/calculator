# Full-Stack Calculator

A responsive calculator with a React and TypeScript frontend and a Go REST API.

Supported operations:

- Addition, subtraction, multiplication, and division
- Exponentiation, square root, and percentage

Percentage is calculated as `(A / 100) * B`.

## Project structure

```text
backend/     Go REST API and tests
frontend/    React UI and tests
Dockerfile   Full-stack container build
```

## Requirements

- Go 1.27+
- Node.js 24+
- npm 11+
- Docker (optional)

## Run the application

### Backend

```powershell
cd backend
go run ./cmd/server
```

The API runs at `http://localhost:8080`.

### Frontend

Open another terminal:

```powershell
cd frontend
npm.cmd install
npm.cmd run dev
```

Open `http://localhost:5173`.

On macOS or Linux, use `npm` instead of `npm.cmd`.

## API examples

### Health check

```http
GET /health
```

Response:

```json
{"status":"ok"}
```

### Calculate

```http
POST /api/v1/calculate
Content-Type: application/json
```

Example request:

```json
{
  "operation": "multiply",
  "operandA": 7,
  "operandB": 6
}
```

Response:

```json
{"result":42}
```

Valid operations are `add`, `subtract`, `multiply`, `divide`, `power`, `sqrt`, and `percentage`. Square root only requires `operandA`.

Example error:

```json
{
  "error": {
    "code": "division_by_zero",
    "message": "cannot divide by zero"
  }
}
```

## Tests and coverage

### Backend

The backend uses Go's built-in `testing`, `httptest`, and coverage tools.

```powershell
cd backend
New-Item -ItemType Directory -Path .\coverage -Force | Out-Null
go test ./... "-coverprofile=.\coverage\coverage.out"
go tool cover "-html=.\coverage\coverage.out" "-o=.\coverage\index.html"
```

Open `backend/coverage/index.html` to view the report. Current overall coverage is **76.9%**, with **100% coverage of the calculation logic**.

### Frontend

The frontend uses Vitest, React Testing Library, user-event, jsdom, and V8 coverage.

```powershell
cd frontend
npm.cmd install
npm.cmd run test:coverage
```

Open `frontend/coverage/index.html` to view the report. The suite has **8 tests** and current statement coverage is **83.54%**.

## Design decisions

- One `POST /api/v1/calculate` endpoint provides a consistent contract for every operation.
- Calculation logic is separated from HTTP handlers so it can be unit tested directly.
- The API validates missing values, unsupported operations, division by zero, negative square roots, and non-finite results.
- The frontend is responsive and uses a traditional calculator layout.
- Component tests mock the API; the API client and Go handlers are tested separately.
- `GET /health` provides a simple service health check.

## Docker (optional)

The multi-stage Dockerfile builds React and Go, then serves the complete application from one container.

Build the image from the project root:

```powershell
docker build -t full-stack-calculator .
```

Run it in the background:

```powershell
docker run --detach --rm --name calculator -p 8080:8080 full-stack-calculator
```

Open `http://localhost:8080` and verify the API at `http://localhost:8080/health`.

Check or stop the container:

```powershell
docker ps
docker stop calculator
```

After code changes, run the build command again to update the image.

## AI tooling

OpenAI Codex was used as a development assistant to help organize the project, set up automated tests and coverage, improve the responsive interface, configure Docker, and review the documentation. All generated changes were reviewed and tested locally.
