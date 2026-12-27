export const monthNames = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
] as const;

export const weekdayNames = [
  'Sunday',
  'Monday',
  'Tuesday',
  'Wednesday',
  'Thursday',
  'Friday',
  'Saturday',
] as const;

const shortened = 3;

export const shortMonth = (month: number): string => (monthNames[month] ?? '').slice(0, shortened);

export const shortWeekday = (weekday: number): string =>
  (weekdayNames[weekday] ?? '').slice(0, shortened);
