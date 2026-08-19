import { useEffect, useState } from "react";
import { ErrorState } from "./ErrorState";
import { Header } from "./Header";
import { HistoricalBaselineCard } from "./HistoricalBaselineCard";
import { LimitationsCard } from "./LimitationsCard";
import { LoadingState } from "./LoadingState";
import { RecommendationCard } from "./RecommendationCard";
import { WeatherCard } from "./WeatherCard";
import type { Recommendation } from "../models/recommendation";
import { getRecommendation } from "../services/recommendationService";

export function App() {
  const [data, setData] = useState<Recommendation | null>(null);
  const [error, setError] = useState("");

  async function loadRecommendation() {
    setError("");

    try {
      const recommendation = await getRecommendation();
      setData(recommendation);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Request failed");
    }
  }

  useEffect(() => {
    loadRecommendation();
  }, []);

  return (
    <main>
      <Header onRefresh={loadRecommendation} />

      {error && <ErrorState message={error} />}
      {!data && !error && <LoadingState />}
      {data && (
        <>
          <RecommendationCard recommendation={data} />
          <div className="grid">
            <HistoricalBaselineCard historical={data.historical} />
            <WeatherCard weather={data.weather} />
          </div>
          <LimitationsCard generatedAt={data.generatedAt} />
        </>
      )}
    </main>
  );
}
