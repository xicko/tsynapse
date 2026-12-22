import { quickActionGroups } from './quick-actions';

const actions = quickActionGroups.flatMap(({ rows }) => rows.flat()).filter((action) => !!action);
const smallestScreen = { width: 720, height: 1280 };

test('every action has its own name for a screen reader', () => {
  const names = actions.map(({ label, name }) => name ?? label);
  expect(new Set(names).size).toBe(names.length);
});

test.each(actions.map((action) => [action.name ?? action.label, action.input]))(
  '%s sends a key by its name or a swipe that fits on a small screen',
  (_, { kind, key, x, y, toX, toY, durationMs }) => {
    if (kind === 'key') {
      expect(key).toMatch(/^[A-Z][A-Z_]{1,39}$/);
      return;
    }
    expect(kind).toBe('swipe');
    expect(durationMs).toBeGreaterThan(0);
    for (const across of [x, toX]) expect(across).toBeLessThan(smallestScreen.width);
    for (const down of [y, toY]) expect(down).toBeLessThan(smallestScreen.height);
  },
);
