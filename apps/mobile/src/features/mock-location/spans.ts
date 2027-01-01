import { t } from '@lingui/core/macro';

const metersInKm = 1000;
const wholeFrom = 100;
const secondsInMinute = 60;
const minutesInHour = 60;
const hoursInDay = 24;

export function lengthInWords(meters: number): string {
  if (Math.round(meters) < metersInKm) return t`${Math.round(meters)} m`;
  const km = meters / metersInKm;
  return t`${km < wholeFrom ? km.toFixed(1) : Math.round(km).toLocaleString('en')} km`;
}

export function minutesInWords(minutes: number): string {
  const hours = Math.floor(minutes / minutesInHour);
  const rest = minutes % minutesInHour;
  if (hours === 0) return t`${rest} min`;
  if (rest === 0 || hours >= hoursInDay) return t`${hours} h`;
  return t`${hours} h ${rest} min`;
}

export function timeFor(meters: number, metersPerSecond: number): string {
  const minutes = Math.round(meters / metersPerSecond / secondsInMinute);
  return minutes === 0 ? t`less than a minute` : minutesInWords(minutes);
}
