import { formatDateTime } from "../utils/formatters";

type LimitationsCardProps = {
  generatedAt: string;
};

export function LimitationsCard({ generatedAt }: LimitationsCardProps) {
  return (
    <section className="limitations">
      <h3>Decision limitations</h3>
      <p>
        This recommendation can be misleading because historical trips may not
        reflect unusual events, current vehicle supply, traffic, transit
        disruptions, or future demand. Weather is only one live signal, and the
        imported dataset is a sample rather than the full trip population.
      </p>
      <small>Generated: {formatDateTime(generatedAt)}</small>
    </section>
  );
}
