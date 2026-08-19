# Chicago Mobility Advisor

A small decision-support web application for a mobility operator.

It combines:

- **Historical mobility data:** Chicago Transportation Network Providers (TNP) Trips.
- **Live context:** Open-Meteo current weather.
- **Decision:** exactly one recommendation to either **increase** or **maintain** vehicle availability in the historically highest-demand community area for the current Chicago weekday and hour.

## Architecture

```text
React + TypeScript
        |
        v
      Go API
      /     \
 SQLite      Open-Meteo
    |
Chicago TNP historical trips
```

## Screenshot

![Chicago Mobility Advisor UI](assets/screenshot.png)

## Additional documentation

- [Architecture and AI report](assets/architecture-and-ai-report.md)

## Prerequisites

- Go 1.22+
- Node.js 20+
- npm

## 1. Clone and enter the project

```bash
git clone https://github.com/Shivam-2326/chicago-mobility-advisor.git
cd chicago-mobility-advisor
```

## 2. Download Go dependencies

```bash
cd backend
go mod tidy
```

## 3. Import historical trip data

The importer calls the City of Chicago Socrata API and imports a manageable subset.
It requires outbound network access to `data.cityofchicago.org` while the command runs.

```bash
go run ./cmd/importer -limit 50000
```

The default SQLite database is created as:

```text
backend/mobility.db
```

For a larger historical sample:

```bash
go run ./cmd/importer -limit 100000
```

The importer also seeds Chicago's 77 community areas.

## 4. Run the backend

From `backend/`:

```bash
go run .
```

The API starts on:

```text
http://localhost:8080
```

Useful endpoints:

```text
GET /api/health
GET /api/meta
GET /api/recommendation
```

Test directly:

```bash
curl http://localhost:8080/api/recommendation
```

## 5. Run the frontend

Open another terminal:

```bash
cd frontend
npm install
npm run dev
```

If you see import/type issues related to `react` or `react-dom`, install the type definitions:

```bash
npm i --save-dev @types/react
npm i --save-dev @types/react-dom
```

Vite prints the local URL, usually:

```text
http://localhost:5173
```

The frontend expects the Go API at `http://localhost:8080`.

To override it:

```bash
VITE_API_URL=http://localhost:8080 npm run dev
```

## Tests

From `backend/`:

```bash
go test ./...
```

The project includes three focused tests:

1. Adverse weather changes the recommendation to increase availability.
2. SQLite performs the historical demand aggregation and ranking correctly.
3. Open-Meteo failure is returned as a clean error.

## Database schema

The schema is in:

```text
backend/migrations/001_init.sql
```

Tables:

### `community_areas`

Stores Chicago community area IDs and names.

### `trips`

Stores the subset of TNP trips needed by the recommendation:

- trip ID
- start timestamp
- pickup community area
- trip duration
- trip miles

## SQL decision logic

The application deliberately performs the main historical calculation in SQL.

For the current Chicago weekday and hour, SQLite:

1. groups trips by community area and date,
2. counts trips per day,
3. calculates average trips per observed day,
4. ranks community areas using `RANK()`,
5. returns only the top-ranked area.

The application does not load all trips into Go and rank them there.

## Recommendation rule

Historical baseline:

> Find the #1 pickup community area for the current weekday and hour.

Live weather adjustment:

The recommendation is **Increase vehicle availability** when one of these is true:

- precipitation >= 1 mm
- wind speed >= 35 km/h
- weather code >= 51

Otherwise:

> Maintain normal vehicle availability.

The app always returns **one recommendation**.

## Important limitations

The recommendation can be incorrect, incomplete, or misleading because:

- historical demand does not guarantee current demand;
- concerts, sports, holidays, road closures, protests, and other events are not modeled;
- current vehicle supply and surge pricing are unknown;
- real-time traffic and public transit disruptions are not included;
- weather is only one live signal;
- the local database contains an imported sample, not the entire Chicago trip dataset;
- TNP timestamps are privacy-rounded by the source dataset;
- the weather adjustment is a simple heuristic, not a validated predictive model.

## Data sources

Chicago Transportation Network Providers Trips:

https://data.cityofchicago.org/Transportation/Transportation-Network-Providers-Trips-2025-/6dvr-xwnh

## Project structure

```text
.
├── assets/
│   └── screenshot.png
├── backend/
│   ├── cmd/
│   │   └── importer/
│   ├── internal/
│   │   ├── handler/
│   │   ├── model/
│   │   ├── platform/
│   │   ├── repository/
│   │   └── service/
│   ├── migrations/
│   ├── go.mod
│   ├── go.sum
│   ├── main.go
│   ├── main_test.go
│   └── mobility.db
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   ├── models/
│   │   ├── services/
│   │   ├── utils/
│   │   ├── main.tsx
│   │   ├── styles.css
│   │   └── vite-env.d.ts
│   ├── index.html
│   ├── package.json
│   ├── package-lock.json
│   └── tsconfig.json
└── README.md
```
