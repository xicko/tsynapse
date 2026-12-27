import { storage, storageId, storageKeys } from '@/storage/storage';

import { useThemeStore } from './theme-store';

test.each([
  { key: storageKeys.color, value: 'teal', seen: { color: 'teal' } },
  { key: storageKeys.theme, value: 'dark', seen: { choice: 'dark', theme: 'dark' } },
])('a window follows the $key that is chosen in another one', ({ key, value, seen }) => {
  storage.set(key, value);
  dispatchEvent(new StorageEvent('storage', { key: `${storageId}\\${key}` }));
  expect(useThemeStore.getState()).toMatchObject(seen);
});
