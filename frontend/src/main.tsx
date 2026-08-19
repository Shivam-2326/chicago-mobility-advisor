import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import "./styles.css";

type Recommendation = {
  action: string;
  communityArea: string;
  communityAreaId: number;
  reason: string;
  historical: {
    id: number;
    name: string;
    averageTrips: number;
    rank: number;
    observedWeekday: number;
    observedHour: number;
    usedWeekdayFallback: boolean;
  };
  weather: {
    temperature: number;
    precipitation: number;
    weatherCode: number;
    windSpeed: number;
  };
  generatedAt: string;
};

type RawRecommendation = {
  action: string;
  communityArea: string;
  communityAreaId: number;
  reason: string;
  historical: {
    ID: number;
    Name: string;
    AverageTrips: number;
    Rank: number;
    ObservedWeekday: number;
    ObservedHour: number;
    UsedWeekdayFallback: boolean;
  };
  weather: {
    temperature: number;
    precipitation: number;
    weatherCode: number;
    windSpeed: number;
  };
  generatedAt: string;
};

function normalizeRecommendation(body: RawRecommendation): Recommendation {
  return {
    action: body.action,
    communityArea: body.communityArea,
    communityAreaId: body.communityAreaId,
    reason: body.reason,
    historical: {
      id: body.historical.ID,
      name: body.historical.Name,
      averageTrips: body.historical.AverageTrips,
      rank: body.historical.Rank,
      observedWeekday: body.historical.ObservedWeekday,
      observedHour: body.historical.ObservedHour,
      usedWeekdayFallback: body.historical.UsedWeekdayFallback,
    },
    weather: body.weather,
    generatedAt: body.generatedAt,
  };
}

const WEEKDAYS = [
  "Sunday",
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
];

const API = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

function App() {
  const [data, setData] = useState<Recommendation | null>(null);
  const [error, setError] = useState("");

  async function load() {
    setError("");
    try {
      const res = await fetch(`${API}/api/recommendation`);
      const body = await res.json();
      if (!res.ok) throw new Error(body.error ?? "Request failed");
      setData(normalizeRecommendation(body as RawRecommendation));
    } catch (e) {
      setError(e instanceof Error ? e.message : "Request failed");
    }
  }

  useEffect(() => {
    load();
  }, []);

  return (
    <main>
      <header>
        <div>
          <p className="eyebrow">OPERATOR DECISION SUPPORT</p>
          <h1>Chicago Mobility Advisor</h1>
        </div>
        <button onClick={load}>Refresh</button>
      </header>

      {error && (
        <section className="error">
          <h2>Unable to generate recommendation</h2>
          <p>{error}</p>
          <p>
            Make sure the backend is running and historical data has been
            imported.
          </p>
        </section>
      )}
      {!data && !error && (<p className="loading">Loading current recommendation…</p>)}
      {data && (
        <>
          <section className="recommendation">
            <p className="eyebrow">CURRENT RECOMMENDATION</p>
            <h2>{data.action}</h2>
            <h3>📍 {data.communityArea}</h3>
            <p>{data.reason}</p>
            <small>Community area ID: {data.communityAreaId}</small>
          </section>
          <div className="grid">
            <section className="card">
              <h3>Historical baseline</h3>
              <dl>
                <dt>Area rank</dt>
                <dd>#{data.historical.rank}</dd>
                <dt>Average trips / observed day</dt>
                <dd>{data.historical.averageTrips.toFixed(1)}</dd>
                <dt>Observed weekday</dt>
                <dd>
                  {WEEKDAYS[data.historical.observedWeekday] ??
                    data.historical.observedWeekday}
                </dd>
                <dt>Observed hour</dt>
                <dd>
                  {String(data.historical.observedHour).padStart(2, "0")}:00
                </dd>
                <dt>Weekday fallback used</dt>
                <dd>{data.historical.usedWeekdayFallback ? "Yes" : "No"}</dd>
              </dl>
            </section>
            <section className="card">
              <h3>Live weather</h3>
              <dl>
                <dt>Temperature</dt>
                <dd>{data.weather.temperature.toFixed(1)} °C</dd>
                <dt>Precipitation</dt>
                <dd>{data.weather.precipitation.toFixed(1)} mm</dd>
                <dt>Wind speed</dt>
                <dd>{data.weather.windSpeed.toFixed(1)} km/h</dd>
                <dt>Weather code</dt>
                <dd>{data.weather.weatherCode}</dd>
              </dl>
            </section>
          </div>
          <section className="limitations">
            <h3>Decision limitations</h3>
            <p>
              This recommendation can be misleading because historical trips may
              not reflect unusual events, current vehicle supply, traffic,
              transit disruptions, or future demand. Weather is only one live
              signal, and the imported dataset is a sample rather than the full
              trip population.
            </p>
            <small>
              Generated: {new Date(data.generatedAt).toLocaleString()}
            </small>
          </section>
        </>
      )}
    </main>
  );
}

createRoot(document.getElementById("root")!).render(<App />);
