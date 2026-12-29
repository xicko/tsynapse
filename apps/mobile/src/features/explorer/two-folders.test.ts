import {
  addressOfFolders,
  foldersIn,
  goneTo,
  shownPanes,
  withBeside,
  withoutPane,
} from './two-folders';

const home = { deviceId: 'laptop', placeId: 'home', path: 'Trips' };
const disk = { deviceId: 'server', placeId: 'disk:backup', path: '' };
const one = foldersIn({ on: 'laptop', place: 'home', path: 'Trips' });

test('a second folder opens beside the first and takes the next step', () => {
  const two = withBeside(one, disk);
  expect(two).toEqual({ first: home, second: disk, active: 'second' });
  expect(foldersIn(addressOfFolders(two))).toEqual(two);
  const deeper = goneTo(two, { ...disk, path: 'Old' });
  expect(shownPanes(deeper).map(({ spot }) => spot.path)).toEqual(['Trips', 'Old']);
});

test('the folder that stays keeps its side', () => {
  const left = withoutPane(withBeside(one, disk), 'first');
  expect(left).toEqual({ first: undefined, second: disk, active: 'second' });
  expect(foldersIn(addressOfFolders(left))).toEqual(left);
  expect(withBeside(left, home)).toEqual({ first: home, second: disk, active: 'first' });
});

test('an address that names a side without a folder shows the other one', () => {
  expect(foldersIn({ on: 'laptop', place: 'home', path: 'Trips', side: '2' })).toEqual(one);
  expect(shownPanes(foldersIn({}))).toEqual([]);
});
