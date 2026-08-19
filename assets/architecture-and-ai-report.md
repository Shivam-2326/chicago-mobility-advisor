# Chicago Mobility Advisor - Project Report

## Short architecture overview

Chicago Mobility Advisor is a small full-stack web application designed to produce a single operational recommendation for a mobility operator in Chicago.

At a high level:

- The **frontend** is built with **React + TypeScript** and displays the recommendation and supporting context.
- The **backend** is a **Go API** that coordinates the recommendation flow.
- The backend reads historical trip data from **SQLite**.
- The backend also calls **Open-Meteo** to fetch current weather conditions.
- The final recommendation combines a **historical demand baseline** with a **live weather adjustment**.

### End-to-end flow

1. Historical trip data is imported into SQLite from the Chicago TNP dataset.
2. A client requests `GET /api/recommendation`.
3. The Go backend determines the current Chicago weekday and hour.
4. SQLite computes the historically highest-demand pickup community area for that time slot.
5. The backend fetches live weather for Chicago from Open-Meteo.
6. The backend applies a simple weather heuristic:
   - **Increase vehicle availability** if weather is adverse.
   - Otherwise **Maintain normal vehicle availability**.
7. The API returns one recommendation object to the frontend.

### Main architectural decision

A key design choice was to keep the demand aggregation and ranking logic in **SQL**, not in Go. That keeps the heavy filtering, grouping, averaging, and ranking close to the database and avoids loading unnecessary trip rows into application memory.

---

## Database design and important SQL queries

### Database design

The database is intentionally minimal and supports only what the recommendation needs.

#### 1. `community_areas`
Stores Chicago community area identifiers and names.

- `id INTEGER PRIMARY KEY`
- `name TEXT NOT NULL`

This table is used to translate numeric community area IDs into readable names in the recommendation response.

#### 2. `trips`
Stores the imported subset of historical TNP trip data.

- `id TEXT PRIMARY KEY`
- `trip_start_timestamp TEXT NOT NULL`
- `pickup_community_area INTEGER NOT NULL`
- `trip_seconds INTEGER`
- `trip_miles REAL`

`pickup_community_area` references `community_areas(id)`.

The design is deliberately narrow: only fields that are useful for time-based demand estimation and light metadata are stored. This keeps ingestion and query complexity lower.

### Indexing

The schema includes:

- `idx_trips_time_area` on `(trip_start_timestamp, pickup_community_area)`

This index supports the recommendation query pattern, which filters and aggregates trips by time and community area.

### Why SQLite works here

SQLite is a good fit because:

- the project is small and self-contained;
- no separate database server is required;
- analytical SQL features such as CTEs and window functions are available;
- it is sufficient for a demo or take-home style decision-support tool.

The trade-off is that SQLite is not ideal for large-scale concurrency or very large historical datasets without additional optimization.

### Important SQL query: top historical demand area

The most important query is in `backend/internal/repository/trip_repository.go`.

Its job is to determine the historically top pickup community area for the current Chicago weekday and hour. The logic works in stages:

1. **Find observed slots** from the imported trip data.
2. **Choose the best available slot** for the requested weekday/hour.
   - Prefer the same weekday.
   - Prefer the nearest hour.
   - Fall back across weekdays only when necessary.
3. **Count trips per community area per day** for the chosen slot.
4. **Average trips per observed day** for each community area.
5. **Rank community areas** using `RANK()`.
6. Return the top-ranked area.

### Why the fallback exists

Real imported data may not contain trips for every weekday/hour combination, especially when only a sample is loaded. Instead of returning no recommendation whenever the exact slot is missing, the query falls back to the nearest historically populated slot.

That improves availability, but it also introduces approximation: the selected historical baseline may not exactly match the current weekday and hour.

### SQL techniques used

The query uses:

- **CTEs (`WITH`)** to structure the logic into readable stages;
- **`strftime()`** to extract weekday and hour from timestamps;
- **`COUNT(*)`** to count trips per day;
- **`AVG()`** to compute average trips per observed day;
- **`RANK() OVER (...)`** to perform ranking in the database.

### Important recommendation logic outside SQL

After SQL returns the top historical area, the backend applies a weather rule in `backend/internal/service/recommendation_service.go`.

The recommendation changes to **Increase vehicle availability** if any of the following is true:

- precipitation >= 1.0 mm
- wind speed >= 35 km/h
- weather code >= 51

Otherwise, the action is **Maintain normal vehicle availability**.

This keeps the SQL focused on historical demand and the Go service focused on combining historical and live context.

---

## Assumptions, trade-offs, and known limitations of the recommendation

## Assumptions

The solution makes several explicit and implicit assumptions:

- Historical pickup volume is a reasonable proxy for near-term demand.
- The most relevant time slice is the **current Chicago weekday and hour**.
- Adverse weather tends to increase mobility pressure or make availability more operationally important.
- A single top community area is enough to support a concise operator-facing recommendation.
- The imported subset of Chicago TNP data is large enough to be directionally useful.
- Privacy-rounded timestamps in the source dataset are still adequate for hourly aggregation.

## Trade-offs

### 1. Simplicity vs predictive power
The recommendation is intentionally heuristic rather than fully predictive.

- **Benefit:** easy to explain, fast to implement, and easy to validate.
- **Cost:** lower accuracy than a richer forecasting model.

### 2. SQLite-based aggregation vs application-side processing
The project pushes ranking and aggregation into SQL.

- **Benefit:** efficient and clean separation of concerns.
- **Cost:** SQL becomes more complex, especially with fallback logic.

### 3. Single recommendation vs richer operational planning
The app always returns exactly one recommendation.

- **Benefit:** satisfies the requirement clearly and avoids overcomplicating the UX.
- **Cost:** operators do not see a ranked list, confidence band, or alternative candidate areas.

### 4. Sampled historical import vs full dataset
The importer loads a manageable subset.

- **Benefit:** faster setup and lighter local storage.
- **Cost:** historical rankings may shift if more complete data is loaded.

### 5. Rule-based weather adjustment vs learned weather impact
Weather influence is implemented with thresholds.

- **Benefit:** transparent and deterministic.
- **Cost:** thresholds are not calibrated from observed business outcomes.

## Known limitations

- The recommendation is not a demand forecast model.
- It does not consider special events, holidays, concerts, sports games, protests, or road closures.
- It does not include current vehicle supply, driver availability, dispatch constraints, or pricing signals.
- It does not model traffic or public transit disruptions.
- It uses only one live external context source: current weather.
- The historical dataset is imported as a sample rather than as the complete source dataset.
- The fallback-to-nearest-slot behavior can improve availability but reduce temporal precision.
- Ties are resolved deterministically by query ordering, but that does not mean tied areas are operationally equivalent in reality.
- The recommendation is city-level weather aware, not neighborhood-specific weather aware.

---

## AI tools used and how they were used

I used multiple AI tools for different parts of the project:

### 1. GitHub Copilot
**Used for:** inline coding assistance, boilerplate acceleration, and quick code completions while implementing backend and frontend pieces.

Typical uses:

- generating handler and service scaffolding;
- speeding up repetitive struct and interface definitions;
- suggesting test skeletons;
- helping with UI component and TypeScript typing patterns.

### 2. GPT-5.4 for planning
**Used for:** solution planning, architecture decisions, decomposing the implementation into manageable steps, and checking whether the approach matched the assignment requirements.

Typical uses:

- deciding to keep the main ranking logic in SQL rather than in Go;
- structuring the backend into repository/service/handler layers;
- identifying what to test first;
- refining the recommendation rule and fallback strategy.

### 3. Claude 3.5 Sonnet for execution support
**Used for:** implementation assistance on specific coding tasks, especially when comparing alternative query shapes or refining error-handling and test ideas.

Typical uses:

- improving the SQL query structure with CTEs;
- reviewing fallback logic for sparse historical data;
- suggesting edge cases for backend tests;
- refining API response wording and failure handling.

### 4. GPT-4.1 for documentation
**Used for:** drafting and polishing project documentation, improving clarity, and making technical explanations easier to read.

Typical uses:

- improving architecture descriptions;
- summarizing database design and recommendation limitations;
- writing concise explanations of trade-offs and validation.

If needed, these model names can be adjusted to exactly match the tools you want listed on submission.

---

## Important AI suggestions or outputs I accepted

### Accepted suggestion 1: perform ranking in SQL
One of the most useful suggestions was to keep the historical ranking logic in SQL with CTEs and a window function instead of pulling trip rows into Go and aggregating there.

I accepted this because it:

- better matched the assignment requirement to show SQL-based reasoning;
- was more efficient for aggregation and ranking;
- kept business orchestration in Go and data computation in the repository/database layer.

### Accepted suggestion 2: add fallback behavior for sparse time slots
Another strong suggestion was to avoid failing immediately when the current weekday/hour had no imported historical data, and instead fall back to the nearest populated slot.

I accepted this because sampled data can be sparse, and the fallback made the API more robust and useful during demos and testing.

### Accepted suggestion 3: add focused tests around ranking and error handling
AI suggestions helped identify that testing only the happy path would be weak. I accepted the suggestion to add focused tests for:

- SQL ranking behavior;
- weather service failure;
- fallback when the exact weekday/hour has no data;
- `503` behavior when the trips table is empty.

That improved confidence in the core logic.

---

## At least one AI suggestion I rejected or substantially changed

One suggestion I substantially changed was the idea of turning the recommendation into a more complex weighted score that combined historical demand, weather severity, trip distance, and additional operational heuristics.

I did **not** adopt that design as suggested.

### Why I changed/rejected it

- It would have made the system harder to explain and justify.
- The assignment favored a clean, understandable decision rule over a pseudo-advanced scoring model.
- The available data did not support calibrating weights responsibly.
- It risked creating a more impressive-looking but less trustworthy recommendation.

Instead, I kept the recommendation intentionally simple:

- use SQL to find the top historical area;
- use a transparent weather threshold heuristic to decide between **increase** and **maintain**.

I also rejected suggestions that would have over-engineered the stack, such as introducing a heavier database setup or a more complex forecasting pipeline that the project did not need.

---

## How I reviewed and validated AI-generated code

I did not accept AI output blindly. I reviewed generated code and suggestions in several ways:

### 1. Requirement-by-requirement review
I checked whether the generated code actually matched the assignment requirements:

- one recommendation only;
- historical demand based on Chicago TNP data;
- current weather included;
- SQL used for the main historical demand calculation;
- clear limitations documented.

### 2. Code-level review
I manually reviewed AI-generated code for:

- correctness of control flow;
- whether layering made sense;
- naming clarity;
- unnecessary complexity;
- edge cases such as missing exact time slots and empty tables.

### 3. Test validation
The backend tests were used to validate the highest-risk logic:

- adverse weather flips the action to increase;
- SQL ranking returns the correct top area;
- fallback behavior works when the exact slot is missing;
- weather failures are handled cleanly;
- empty historical data returns `503`.

### 4. Cross-checking SQL behavior
Because SQL correctness was central to the solution, I paid special attention to whether the query truly computed:

- trip counts per date,
- average trips per observed day,
- rank ordering in the database,
- deterministic top-area selection.

### 5. Documentation review
For AI-generated documentation text, I checked that explanations matched the actual implementation instead of describing an idealized design.

---

## Incorrect assumptions or risks introduced by AI tools

AI tools were helpful, but they can introduce subtle risks:

- They may suggest code that looks plausible but does not fully satisfy the assignment.
- They may oversimplify edge cases, especially around time, fallback logic, and SQL semantics.
- They may propose over-engineered designs that are not justified by the available data.
- They may present threshold values or heuristics confidently without validating them empirically.
- They may generate documentation that overstates what the system can really do.

A concrete risk in this project was that an AI tool could easily suggest a recommendation approach that sounded predictive while actually being only heuristic. I mitigated that by explicitly documenting the system as a decision-support heuristic, not a validated predictive model.

Another risk was silent SQL misunderstanding. Window functions, grouping level, and fallback ordering all needed manual review because a small mistake could produce a believable but incorrect top area.

---

## Most technically challenging parts of the solution

### 1. Designing the SQL query correctly
The hardest part was expressing the historical demand selection cleanly in SQL while keeping it accurate and explainable.

The challenge was not just counting trips. It was:

- selecting the relevant weekday/hour slot;
- handling sparse sampled data;
- aggregating by date and area;
- averaging over observed days;
- ranking areas correctly in the database.

### 2. Handling sparse historical coverage
With imported sample data, some weekday/hour combinations may not exist. Returning no result too often would make the app feel brittle, but falling back too aggressively could make the recommendation less faithful to the requested time slot.

Balancing availability and accuracy here was a meaningful design challenge.

### 3. Keeping the recommendation simple without being too naive
It was technically easy to create a more elaborate scoring system, but harder to choose a solution that was simple, defensible, and aligned with the assignment. The challenge was deciding what **not** to add.

### 4. Validating behavior with focused tests
The core logic spans SQL, time handling, HTTP behavior, and an external weather dependency. Creating tests that isolated the important behaviors without becoming overly broad was another technically important part of the solution.

---

## Final reflection

This solution prioritizes clarity, determinism, and practical implementation over predictive sophistication. The architecture is intentionally lightweight, the database design is minimal, and the recommendation logic is transparent enough to explain and defend.

That makes the project a good fit for a compact decision-support prototype, while also making its limitations explicit.