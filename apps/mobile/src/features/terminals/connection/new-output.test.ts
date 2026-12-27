import { createOutputWatch } from './new-output';

const bytes = (length: number) => new Uint8Array(length);

test('output that is only shown again is not new', () => {
  const onNew = jest.fn();
  const watch = createOutputWatch(onNew);
  watch.replay({ bytes: 10 });
  watch.output(bytes(6));
  watch.output(bytes(4));
  expect(onNew).not.toHaveBeenCalled();
  watch.output(bytes(1));
  expect(onNew).toHaveBeenCalledTimes(1);
});

test('a piece that holds the end of the old and something new is new', () => {
  const onNew = jest.fn();
  const watch = createOutputWatch(onNew);
  watch.replay({ bytes: 10 });
  watch.output(bytes(12));
  expect(onNew).toHaveBeenCalledTimes(1);
});
