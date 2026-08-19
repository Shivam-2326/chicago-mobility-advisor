import type { WeatherSnapshot } from "../models/recommendation";

type WeatherCardProps = {
  weather: WeatherSnapshot;
};

export function WeatherCard({ weather }: WeatherCardProps) {
  return (
    <section className="card">
      <h3>Live weather</h3>
      <dl>
        <dt>Temperature</dt>
        <dd>{weather.temperature.toFixed(1)} °C</dd>
        <dt>Precipitation</dt>
        <dd>{weather.precipitation.toFixed(1)} mm</dd>
        <dt>Wind speed</dt>
        <dd>{weather.windSpeed.toFixed(1)} km/h</dd>
        <dt>Weather code</dt>
        <dd>{weather.weatherCode}</dd>
      </dl>
    </section>
  );
}
