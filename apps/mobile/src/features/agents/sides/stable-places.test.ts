import { stablePlaces } from './stable-places';

const after = (...steps: readonly (readonly string[])[]) =>
  steps
    .reduce<ReturnType<typeof stablePlaces>>(stablePlaces, [])
    .map(({ id, shows }) => `${id}:${shows}`);

test('a session keeps its place while the one beside it comes, changes and goes', () => {
  expect(after(['one'])).toEqual(['a:one']);
  expect(after(['one'], ['one', 'two'])).toEqual(['a:one', 'b:two']);
  expect(after(['one'], ['one', 'two'], ['three', 'two'])).toEqual(['a:three', 'b:two']);
  expect(after(['one'], ['one', 'two'], ['two'])).toEqual(['b:two']);
  expect(after(['one'], ['one', 'two'], ['two'], ['two', 'three'])).toEqual(['b:two', 'a:three']);
  expect(after(['one', 'two'], ['two', 'one'])).toEqual(['b:two', 'a:one']);
});
