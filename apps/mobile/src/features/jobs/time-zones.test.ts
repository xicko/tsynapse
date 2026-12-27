import { closestFirst } from '@tsynapse/ui';

import { timeZones } from './time-zones';

test('the zone of the device and UTC stand first, and each zone once', async () => {
  const own = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const names = (await timeZones()).map(({ value }) => value);
  expect(names.slice(0, 2).toSorted()).toEqual(
    [...new Set([own, 'UTC', ...names])].slice(0, 2).toSorted(),
  );
  expect(new Set(names).size).toBe(names.length);
});

test.each([
  ['san francisco', 'America/Los_Angeles'],
  ['new york', 'America/New_York'],
  ['Calcutta', 'Asia/Kolkata'],
  ['kiev', 'Europe/Kyiv'],
  ['new zealand', 'Pacific/Auckland'],
])('"%s" finds %s', async (typed, zone) => {
  const found = closestFirst(await timeZones(), typed, ({ label, detail, foundBy = '' }) => ({
    name: label,
    others: `${detail} ${foundBy}`,
  }));
  expect(found[0]?.value).toBe(zone);
});
