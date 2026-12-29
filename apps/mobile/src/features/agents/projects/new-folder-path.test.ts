import { newFolderPath } from './new-folder-path';

test.each([
  ['/home/me/projects', 'The shop', '/home/me/projects/The-shop'],
  ['/', 'shop', '/shop'],
  ['C:\\Projects', 'Shop: part 2', 'C:\\Projects\\Shop-part-2'],
  ['/code', ' ../secret/. ', '/code/secret'],
  ['/code', 'Миний дэлгүүр', '/code/Миний-дэлгүүр'],
  ['/code', '', '/code/'],
  [undefined, 'shop', ''],
])('in %s the project "%s" gets the folder %s', (root, name, path) => {
  expect(newFolderPath(root, name)).toBe(path);
});
