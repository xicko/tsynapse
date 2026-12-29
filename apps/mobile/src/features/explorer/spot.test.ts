import { addressOf, keyOf, spotIn, spotOfKey } from './spot';

test.each(['', 'Trips/Lake', '100% sure & more/a=b', 'line\nbreak', 'Монгол/caf‛E9'])(
  'the path %j comes back from its address',
  (path) => {
    const spot = { deviceId: 'laptop', placeId: 'disk:backup', path };
    expect(spotOfKey(keyOf(spot))).toEqual(spot);
    expect(spotIn(addressOf(spot))).toEqual(spot);
  },
);

test('an address without a place shows none', () => {
  expect(spotIn({ on: 'laptop', path: 'Trips' })).toBeUndefined();
  expect(spotIn({ on: ['laptop', 'server'], place: 'home' })).toBeUndefined();
});
