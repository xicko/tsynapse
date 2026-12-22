import { parseMacAddress } from './mac-address';

test.each([
  '00:00:5e:00:53:01',
  '00-00-5E-00-53-01',
  '00005e005301',
  '0000.5e00.5301',
  ' 00 00 5e 00 53 01 ',
  '00:00:5e-00-53-01',
])('%s is understood', (input) => {
  expect(parseMacAddress(input)).toBe('00:00:5e:00:53:01');
});

test.each(['', '00:00:5e:00:53', '00:00:5e:00:53:01:02', '00:00:5e:00:53:0g', 'desktop'])(
  '%s is refused',
  (input) => {
    expect(parseMacAddress(input)).toBeUndefined();
  },
);
