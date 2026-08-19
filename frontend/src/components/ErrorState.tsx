type ErrorStateProps = {
  message: string;
};

export function ErrorState({ message }: ErrorStateProps) {
  return (
    <section className="error">
      <h2>Unable to generate recommendation</h2>
      <p>{message}</p>
      <p>
        Make sure the backend is running and historical data has been imported.
      </p>
    </section>
  );
}
