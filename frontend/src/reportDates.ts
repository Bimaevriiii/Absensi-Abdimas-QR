export function monthDays(month: string): string[] {
  if (!/^\d{4}-\d{2}$/.test(month)) return [];
  const first = new Date(month + '-01T00:00:00Z');
  const count = new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 0)).getUTCDate();
  return Array.from({ length: count }, (_, i) => `${month}-${String(i + 1).padStart(2, '0')}`);
}

export function dayLabel(day: string, options: Intl.DateTimeFormatOptions = { day: 'numeric', month: 'short', year: 'numeric' }): string {
  return day ? new Intl.DateTimeFormat('id-ID', { ...options, timeZone: 'UTC' }).format(new Date(day + 'T00:00:00Z')) : '';
}

export function calendarOffset(month: string): number {
  return (new Date(month + '-01T00:00:00Z').getUTCDay() + 6) % 7;
}

export function shiftMonth(month: string, delta: number): string {
  const date = new Date(month + '-01T00:00:00Z');
  date.setUTCMonth(date.getUTCMonth() + delta);
  return date.toISOString().slice(0, 7);
}
