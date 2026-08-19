import type { Recommendation } from "../models/recommendation";

type RecommendationCardProps = {
  recommendation: Recommendation;
};

export function RecommendationCard({ recommendation }: RecommendationCardProps) {
  return (
    <section className="recommendation">
      <p className="eyebrow">CURRENT RECOMMENDATION</p>
      <h2>{recommendation.action}</h2>
      <h3>📍 {recommendation.communityArea}</h3>
      <p>{recommendation.reason}</p>
      <small>Community area ID: {recommendation.communityAreaId}</small>
    </section>
  );
}
