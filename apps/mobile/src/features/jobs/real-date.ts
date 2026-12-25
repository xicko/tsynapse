export function realDate(text: string): string | undefined {
  const date = text.trim().replaceAll(/[/.]/g, '-');
  const time = /^\d{4}-\d{2}-\d{2}$/.test(date) ? new Date(`${date}T00:00:00Z`) : undefined;
  if (!time || Number.isNaN(time.getTime())) return undefined;
  return time.toISOString().startsWith(date) ? date : undefined;
}
