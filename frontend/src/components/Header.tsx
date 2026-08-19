type HeaderProps = {
  onRefresh: () => void;
};

export function Header({ onRefresh }: HeaderProps) {
  return (
    <header>
      <div>
        <p className="eyebrow">OPERATOR DECISION SUPPORT</p>
        <h1>Chicago Mobility Advisor</h1>
      </div>
      <button onClick={onRefresh}>Refresh</button>
    </header>
  );
}
