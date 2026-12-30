import { placeAtHome } from './place-at-home';
import type { Place } from './provider';

const place = (id: string, kind: Place['kind'], folder?: string): Place => ({
  ...{ id, kind, state: 'ready', can: [] },
  ...(folder === undefined ? {} : { folder }),
});

const onLinux = [
  place('home', 'home', '/home/someone'),
  place('documents', 'documents', '/home/someone/Documents'),
  place('system', 'system', '/'),
  place('trash', 'trash', '/home/someone/.local/share/Trash/files'),
  place('server:nas', 'server'),
];
const onWindows = [
  place('home', 'home', 'C:\\Users\\someone'),
  place('disk:c', 'disk', 'C:\\'),
  place('disk:d', 'disk', 'D:\\'),
];

test.each([
  [onLinux, 'home', 'Trips/2026', '~/Trips/2026'],
  [onLinux, 'home', 'back\\slash', '~/back\\slash'],
  [onLinux, 'documents', 'Plans', '~/Documents/Plans'],
  [onLinux, 'system', 'home/someone/Trips', '~/Trips'],
  [onWindows, 'home', 'Trips/2026', '~/Trips/2026'],
  [onWindows, 'disk:c', 'Users/someone/Trips', '~/Trips'],
])('a folder in the home folder is named from there (%#)', (places, placeId, path, written) => {
  expect(placeAtHome(places, placeId, path)).toBe(written);
});

test.each([
  ['the home folder itself', onLinux, 'home', ''],
  ['a folder beside it', onLinux, 'system', 'home/someone-else/Trips'],
  ['another disk', onWindows, 'disk:d', 'Users/someone/Trips'],
  ['a server', onLinux, 'server:nas', 'Trips'],
  ['the trash', onLinux, 'trash', 'Trips'],
  ['a name that is no text', onLinux, 'home', 'caf‛E9'],
  ['a name that would lose its last space', onLinux, 'home', 'Trips '],
  ['a place that is gone', onLinux, 'disk:x', 'Trips'],
])('%s has no such name', (_, places, placeId, path) => {
  expect(placeAtHome(places, placeId, path)).toBeUndefined();
});
