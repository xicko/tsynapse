import { isWithin } from './find-folders';

test.each([
  ['/home/me/projects', '/home/me/projects', true],
  ['/home/me/projects', '/home/me/projects/shop', true],
  ['/home/me/projects', '/home/me/projects-old', false],
  ['/home/me/projects', '/home/me/Projects/shop', false],
  ['/', '/srv', true],
  ['C:\\code', 'c:\\Code\\shop', true],
  ['C:\\code', 'C:\\coder', false],
  ['C:\\', 'C:\\code', true],
])('%s holds %s: %s', (root, folder, holds) => {
  expect(isWithin(root, folder)).toBe(holds);
});
