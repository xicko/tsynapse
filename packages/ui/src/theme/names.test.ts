import { scale } from './scale';
import { themes } from './themes';

test('no size, line or layer is called like a colour, because the colour would win', () => {
  const colours = new Set(Object.values(themes).flatMap((theme) => Object.keys(theme)));
  const named = Object.values(scale).flatMap((names) => Object.keys(names));
  expect(named.filter((name) => colours.has(name))).toEqual([]);
});
