import { parseLiveFrame } from './live-frames';

const read = (frame: unknown) => parseLiveFrame(JSON.stringify(frame));

test('a snapshot without blocks says that nothing is written', () => {
  expect(read({ type: 'snapshot' })).toEqual({ type: 'snapshot', blocks: [], ended: [] });
});

test('a snapshot tells the open blocks and what became of the last ones', () => {
  expect(
    read({
      type: 'snapshot',
      blocks: [{ id: '1-2', kind: 'message', text: 'Hello' }],
      ended: [{ id: '1-1', sequence: 7 }, { id: '1-0' }],
    }),
  ).toEqual({
    type: 'snapshot',
    blocks: [{ id: '1-2', kind: 'message', text: 'Hello' }],
    ended: [
      { id: '1-1', sequence: 7 },
      { id: '1-0', sequence: undefined },
    ],
  });
});

test('what a newer hub adds is left out', () => {
  expect(read({ type: 'heartbeat' })).toBeUndefined();
  expect(read({ type: 'open', id: '1', kind: 'picture', text: 'x' })).toBeUndefined();
  expect(
    read({
      type: 'snapshot',
      blocks: [
        { id: '1', kind: 'picture', text: 'x' },
        { id: '2', kind: 'message', text: 'y', mood: 'calm' },
      ],
    }),
  ).toEqual({ type: 'snapshot', blocks: [{ id: '2', kind: 'message', text: 'y' }], ended: [] });
});

test('nothing breaks on what is not a frame', () => {
  for (const message of ['', 'null', '7', '[]', '{', '{"type":"text"}', '{"type":"done"}']) {
    expect(parseLiveFrame(message)).toBeUndefined();
  }
});
