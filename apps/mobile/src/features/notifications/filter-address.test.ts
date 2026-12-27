import { addressOfFilter, filterFromAddress } from './filter-address';
import { noFilter, type NotificationFilter } from './notification-filter';

const now = new Date(2026, 11, 27, 14, 30).getTime();
const read = (address: Parameters<typeof filterFromAddress>[0]) => filterFromAddress(address, now);

const everything: NotificationFilter = {
  search: 'two words, and more',
  platform: 'android',
  deviceIds: ['one', 'two'],
  app: { id: 'com.example.chat', name: 'Example Chat' },
  time: { from: '2026-12-26T18:00', until: '2026-12-27' },
  onlyOpen: true,
};

test('a filter comes back from its address', () => {
  expect(read(addressOfFilter(everything))).toEqual(everything);
  expect(read(addressOfFilter(noFilter))).toEqual(noFilter);
});

test.each([
  [{ from: '2026-12-26T18:00' }, '2026-12-26T18:00/'],
  [{ until: '2026-12-01' }, '/2026-12-01'],
  [{ from: '2026-12-22', until: '2027-01-03' }, '2026-12-22/2027-01-03'],
])('the range %j is %j in the address', (time, text) => {
  const filter = { ...noFilter, time };
  expect(addressOfFilter(filter)['time']).toBe(text);
  expect(read({ time: text })).toEqual(filter);
});

test.each([
  ['today', { from: '2026-12-27', until: '2026-12-27' }],
  ['yesterday', { from: '2026-12-26', until: '2026-12-26' }],
  ['week', { from: '2026-12-21', until: '2026-12-27' }],
  ['any', {}],
  ['2027-01-03/2026-12-22', {}],
  ['2026-12-26T25:00/', {}],
])('the address of before with %j still works', (text, time) => {
  expect(read({ time: text })).toEqual({ ...noFilter, time });
});

test('no filter leaves nothing in the address', () => {
  expect(Object.values(addressOfFilter(noFilter)).filter((value) => value !== undefined)).toEqual(
    [],
  );
});

test('what the address says wrong is as if it said nothing', () => {
  const wrong = {
    os: 'amiga',
    time: 'tomorrow',
    still: 'maybe',
    device: ',',
    app: '',
    q: ['a', 'b'],
  };
  expect(read(wrong)).toEqual(noFilter);
});

test('an app without its name is shown with its id', () => {
  expect(read({ app: 'com.example.chat' }).app).toEqual({
    id: 'com.example.chat',
    name: 'com.example.chat',
  });
});
