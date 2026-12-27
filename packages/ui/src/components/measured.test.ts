import { boxOf } from './measured';

test('a measured box keeps its size in a copy, also when it only inherits it', () => {
  const box = { left: 300, top: 500, width: 44, height: 44 };
  const element = { getBoundingClientRect: () => Object.create(box) as typeof box };
  expect({ ...boxOf(element) }).toEqual(box);
  expect(boxOf(null)).toBeUndefined();
});
