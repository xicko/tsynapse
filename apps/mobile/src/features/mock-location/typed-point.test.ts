import { readPoint } from './typed-point';

test.each([
  ['52.5163, 13.3777', 52.5163, 13.3777],
  ['52.5163 13.3777', 52.5163, 13.3777],
  ['52,5163; 13,3777', 52.5163, 13.3777],
  ['-33.8568,151.2153', -33.8568, 151.2153],
  ['geo:52.5163,13.3777', 52.5163, 13.3777],
  ['33.8568° S, 151.2153° E', -33.8568, 151.2153],
  ['E13.3777 N52.5163', 52.5163, 13.3777],
  [`52°30'58.7"N 13°22'39.7"E`, 52.516306, 13.377694],
  [`-0° 7' 39" 51° 30'`, -0.1275, 51.5],
  ['−33.8568, −151.2153', -33.8568, -151.2153],
])('%s is a place', (text, latitude, longitude) => {
  const point = readPoint(text);
  expect(point?.latitude).toBeCloseTo(latitude, 5);
  expect(point?.longitude).toBeCloseTo(longitude, 5);
});

test.each(['Berlin', '10115 Berlin', 'Platz 5, 12', '152.5, 13.3', '52.5', ''])(
  '%s is no place',
  (text) => expect(readPoint(text)).toBeUndefined(),
);
