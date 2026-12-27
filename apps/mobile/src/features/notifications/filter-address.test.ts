import { addressOfFilter, filterFromAddress } from './filter-address';
import { noFilter, type NotificationFilter } from './notification-filter';

const everything: NotificationFilter = {
  search: 'two words, and more',
  platform: 'android',
  deviceIds: ['one', 'two'],
  app: { id: 'com.example.chat', name: 'Example Chat' },
  period: 'week',
  onlyOpen: true,
};

test('a filter comes back from its address', () => {
  expect(filterFromAddress(addressOfFilter(everything))).toEqual(everything);
  expect(filterFromAddress(addressOfFilter(noFilter))).toEqual(noFilter);
});

test('own days come back from their address, and those in the wrong order are left out', () => {
  const ownDays = { ...noFilter, period: { first: '2026-12-22', last: '2027-01-03' } };
  const address = addressOfFilter(ownDays);
  expect(address['time']).toBe('2026-12-22/2027-01-03');
  expect(filterFromAddress(address)).toEqual(ownDays);
  expect(filterFromAddress({ time: '2027-01-03/2026-12-22' })).toEqual(noFilter);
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
  expect(filterFromAddress(wrong)).toEqual(noFilter);
});

test('an app without its name is shown with its id', () => {
  expect(filterFromAddress({ app: 'com.example.chat' }).app).toEqual({
    id: 'com.example.chat',
    name: 'com.example.chat',
  });
});
