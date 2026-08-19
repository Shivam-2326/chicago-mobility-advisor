import type { Recommendation } from "../models/recommendation";

const API_BASE_URL = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

export async function getRecommendation(): Promise<Recommendation> {
  const response = await fetch(`${API_BASE_URL}/api/recommendation`);
  const body = await response.json();

  if (!response.ok) {
    throw new Error(body.error ?? "Request failed");
  }

  return body as Recommendation;
}
