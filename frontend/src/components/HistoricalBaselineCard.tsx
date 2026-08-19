import type { HistoricalRecommendation } from "../models/recommendation";
import { formatHour, formatWeekday } from "../utils/formatters";

type HistoricalBaselineCardProps = {
  historical: HistoricalRecommendation;
};

export function HistoricalBaselineCard({ historical }: HistoricalBaselineCardProps) {
  return (
    <section className="card">
      <h3>Historical baseline</h3>
      <dl>
        <dt>Area rank</dt>
        <dd>#{historical.rank}</dd>
        <dt>Average trips / observed day</dt>
        <dd>{historical.averageTrips.toFixed(1)}</dd>
        <dt>Observed weekday</dt>
        <dd>{formatWeekday(historical.observedWeekday)}</dd>
        <dt>Observed hour</dt>
        <dd>{formatHour(historical.observedHour)}</dd>
        <dt>Weekday fallback used</dt>
        <dd>{historical.usedWeekdayFallback ? "Yes" : "No"}</dd>
      </dl>
    </section>
  );
}
