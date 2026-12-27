import { monthNames, shortMonth, shortWeekday, weekdayNames } from '../names';

const yearFirst = /^(\d{4})([-/.])(\d{1,2})\2(\d{1,2})$/;
const dayFirst = /^(\d{1,2})\.\s?(\d{1,2})\.\s?(\d{4})$/;
const monthByNumber = /^(\d{4})[-/.](\d{1,2})$/;
const monthByName = /^([a-z]{3,9})\.?,?\s+(\d{4})$/i;
const inWords = /^(?:[a-z]+,?\s+)?(\d{1,2})\.?\s+([a-z]{3,9})\.?,?\s+(\d{4})$/i;

const oneDay = 24 * 60 * 60 * 1000;

const padded = (value: number, length = 2) => String(value).padStart(length, '0');

function dayOf(year: number, month: number, day: number): string | undefined {
  const time = new Date(Date.UTC(year, month - 1, day));
  const exists = time.getUTCMonth() === month - 1 && time.getUTCDate() === day;
  return exists && year > 999 ? `${padded(year, 4)}-${padded(month)}-${padded(day)}` : undefined;
}

function monthOf(name: string): number {
  const typed = name.toLowerCase();
  return monthNames.findIndex((month) => month.toLowerCase().startsWith(typed)) + 1;
}

export function parseDay(text: string): string | undefined {
  const typed = text.trim();
  const [, year, , month, day] = yearFirst.exec(typed) ?? [];
  if (year) return dayOf(Number(year), Number(month), Number(day));
  const [, date, number, itsYear] = dayFirst.exec(typed) ?? [];
  if (date) return dayOf(Number(itsYear), Number(number), Number(date));
  const [, first, name = '', last] = inWords.exec(typed) ?? [];
  return first ? dayOf(Number(last), monthOf(name), Number(first)) : undefined;
}

function partsOf(day: string) {
  const time = new Date(`${day}T00:00:00Z`);
  return {
    weekday: weekdayNames[time.getUTCDay()] ?? '',
    date: time.getUTCDate(),
    month: monthNames[time.getUTCMonth()] ?? '',
    year: time.getUTCFullYear(),
  };
}

export function dayInWords(day: string): string {
  const { weekday, date, month, year } = partsOf(day);
  return `${weekday}, ${date} ${month} ${year}`;
}

export function dayAndMonth(day: string): string {
  const time = new Date(`${day}T00:00:00Z`);
  return `${time.getUTCDate()} ${shortMonth(time.getUTCMonth())}`;
}

export const yearOf = (day: string): number => partsOf(day).year;

export function shortDay(day: string): string {
  const time = new Date(`${day}T00:00:00Z`);
  return `${shortWeekday(time.getUTCDay())} ${dayAndMonth(day)} ${time.getUTCFullYear()}`;
}

export function monthText(year: number, month: number): string {
  return `${padded(year, 4)}-${padded(month)}`;
}

export function thisMonth(): string {
  const now = new Date();
  return monthText(now.getFullYear(), now.getMonth() + 1);
}

export function dayText(time: Date): string {
  return `${monthText(time.getFullYear(), time.getMonth() + 1)}-${padded(time.getDate())}`;
}

export function dayBefore(day: string): string {
  return new Date(Date.parse(`${day}T00:00:00Z`) - oneDay).toISOString().slice(0, 10);
}

export function nearDay(day: string, today: string): string {
  if (day === today) return 'Today';
  if (day === dayBefore(today)) return 'Yesterday';
  const year = yearOf(day);
  return year === yearOf(today) ? dayAndMonth(day) : `${dayAndMonth(day)} ${year}`;
}

export function parseMonth(text: string): string | undefined {
  const typed = text.trim();
  const [, year, number] = monthByNumber.exec(typed) ?? [];
  const [, name = '', itsYear] = monthByName.exec(typed) ?? [];
  const day = year
    ? dayOf(Number(year), Number(number), 1)
    : itsYear && dayOf(Number(itsYear), monthOf(name), 1);
  return day ? day.slice(0, 7) : undefined;
}

export function monthInWords(year: number, month: number): string {
  return `${monthNames[month - 1] ?? ''} ${year}`;
}

export const shortMonths = monthNames.map((_, month) => shortMonth(month));

const [sunday, ...fromMonday] = weekdayNames;

export const weekdays = [...fromMonday, sunday].map((name) => name.slice(0, 2));
