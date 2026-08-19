const WEEKDAYS = [
  "Sunday",
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
];

export function formatWeekday(weekday: number): string | number {
  return WEEKDAYS[weekday] ?? weekday;
}

export function formatHour(hour: number): string {
  return `${String(hour).padStart(2, "0")}:00`;
}

export function formatDateTime(value: string): string {
  return new Date(value).toLocaleString();
}
