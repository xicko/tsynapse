import { createTurns } from './turns';

const small = 1 << 20;
const large = 900 << 20;
const signal = new AbortController().signal;

const settle = () => new Promise<void>((resolve) => setImmediate(resolve));

function office() {
  const turns = createTurns({ atOnce: 3, largeAtOnce: 2 });
  const begun: string[] = [];
  const ends = new Map<string, () => void>();
  const come = (name: string, size: number, within = signal) =>
    turns.take(size, within).then((end) => {
      begun.push(name);
      ends.set(name, end);
    });
  const leave = async (name: string) => {
    ends.get(name)?.();
    await settle();
  };
  return { begun, come, leave };
}

test('large files leave one turn free, and small files overtake them', async () => {
  const { begun, come, leave } = office();
  for (const name of ['film 1', 'film 2', 'film 3']) void come(name, large);
  for (const name of ['photo 1', 'photo 2']) void come(name, small);
  await settle();
  expect(begun).toEqual(['film 1', 'film 2', 'photo 1']);
  await leave('film 1');
  expect(begun.slice(3)).toEqual(['photo 2']);
  await leave('photo 1');
  expect(begun.slice(4)).toEqual(['film 3']);
});

test('who stops waiting takes no turn', async () => {
  const { begun, come, leave } = office();
  const stopped = new AbortController();
  for (const name of ['a', 'b', 'c']) void come(name, small);
  const gone = come('gone', small, stopped.signal);
  void come('d', small);
  stopped.abort();
  await expect(gone).rejects.toThrow('The transfer was stopped.');
  await leave('a');
  expect(begun).toEqual(['a', 'b', 'c', 'd']);
  await expect(come('late', small, stopped.signal)).rejects.toThrow();
});

test('a turn that ends gives way to one that waits only once', async () => {
  const { begun, come, leave } = office();
  for (const name of ['a', 'b', 'c', 'd', 'e']) void come(name, small);
  await settle();
  await leave('a');
  expect(begun).toEqual(['a', 'b', 'c', 'd']);
});
