import type { Place } from './provider';

const writtenAsBytes = '‛';
const windows = '\\';

export function placeAtHome(
  places: readonly Place[],
  placeId: string,
  path: string,
): string | undefined {
  const home = places.find(({ kind }) => kind === 'home')?.folder;
  const place = places.find(({ id }) => id === placeId);
  if (!home || !place?.folder || place.kind === 'trash') return undefined;
  const separator = home.includes(windows) && !home.startsWith('/') ? windows : '/';
  const parts = (folder: string) => folder.split(separator).filter(Boolean);
  const whole = [...parts(place.folder), ...path.split('/').filter(Boolean)];
  const above = parts(home);
  const below = whole.slice(above.length);
  const isBelow = below.length > 0 && above.every((part, index) => part === whole[index]);
  if (!isBelow || path.includes(writtenAsBytes)) return undefined;
  const written = ['~', ...below].join('/');
  return written === written.trim() ? written : undefined;
}
