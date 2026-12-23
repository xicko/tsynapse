const start = Date.UTC(2026, 0, 1) / 1000;
const minutesOfDay = 24 * 60;

export function minutesSince2026(builtAt) {
  const minutes = Math.floor((builtAt - start) / 60);
  if (!Number.isSafeInteger(minutes) || minutes <= 0) {
    throw new Error('the clock of this computer is wrong');
  }
  return minutes;
}

export function desktopVersion(builtAt) {
  const minutes = minutesSince2026(builtAt);
  return `1.${Math.floor(minutes / minutesOfDay)}.${minutes % minutesOfDay}`;
}
