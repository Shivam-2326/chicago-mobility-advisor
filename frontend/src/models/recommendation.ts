export type HistoricalRecommendation = {
  id: number;
  name: string;
  averageTrips: number;
  rank: number;
  observedWeekday: number;
  observedHour: number;
  usedWeekdayFallback: boolean;
};

export type WeatherSnapshot = {
  temperature: number;
  precipitation: number;
  weatherCode: number;
  windSpeed: number;
};

export type Recommendation = {
  action: string;
  communityArea: string;
  communityAreaId: number;
  reason: string;
  historical: HistoricalRecommendation;
  weather: WeatherSnapshot;
  generatedAt: string;
};
