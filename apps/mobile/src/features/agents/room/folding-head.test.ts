import { createFoldingHead, foldsAfter, unfoldsAfter } from './folding-head';

const least = 120;
const usual = { page: 600, parts: 190 };

function busySession() {
  const seen: boolean[] = [];
  const head = createFoldingHead({ least: () => least, onChange: (next) => seen.push(next) });
  const layOut = (taken: number) => {
    const free = usual.page - taken - (seen.at(-1) ? 0 : usual.parts);
    head.conversation(Math.max(free, 0));
    head.hidden('above', Math.max(-free, 0));
  };
  head.part('project', 45);
  head.part('tasks', 45);
  head.part('sites', 100);
  head.allow(true);
  layOut(200);
  return { head, seen, layOut };
}

const pass = (time: number) => jest.advanceTimersByTime(time);

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('folds as soon as the conversation has less than its lines, and only once', () => {
  const { seen, layOut } = busySession();
  pass(unfoldsAfter);
  expect(seen).toEqual([]);
  layOut(300);
  pass(foldsAfter);
  expect(seen).toEqual([true]);
  layOut(300);
  pass(10 * unfoldsAfter);
  expect(seen).toEqual([true]);
});

test('unfolds a while after everything has room again, and not for a moment between two', () => {
  const { seen, layOut } = busySession();
  layOut(300);
  pass(foldsAfter);
  layOut(100);
  pass(unfoldsAfter / 2);
  layOut(300);
  pass(unfoldsAfter);
  expect(seen).toEqual([true]);
  layOut(100);
  pass(unfoldsAfter);
  expect(seen).toEqual([true, false]);
});

test('a site that starts while the head is folded does not unfold it for a moment', () => {
  const { head, seen } = busySession();
  head.part('sites', 0);
  head.conversation(100);
  pass(foldsAfter);
  expect(seen).toEqual([true]);
  head.conversation(290);
  pass(unfoldsAfter / 2);
  head.expect('sites');
  pass(10 * unfoldsAfter);
  expect(seen).toEqual([true]);
});

test('folds and unfolds at once while the page is not seen yet', () => {
  const { head, seen, layOut } = busySession();
  head.arrives(true);
  layOut(300);
  expect(seen).toEqual([true]);
  layOut(100);
  expect(seen).toEqual([true, false]);
  head.arrives(false);
  layOut(300);
  expect(seen).toEqual([true, false]);
  pass(foldsAfter);
  expect(seen).toEqual([true, false, true]);
});

test('counts what scrolls above the field as taken', () => {
  const { head, seen } = busySession();
  head.conversation(130);
  head.hidden('above', 40);
  pass(foldsAfter);
  expect(seen).toEqual([true]);
});

test.each(['typing', 'finger', 'reading further up', 'details', 'list of tasks'] as const)(
  'stands still for %s and catches up afterwards',
  (why) => {
    const { head, seen, layOut } = busySession();
    head.hold(why, true);
    layOut(300);
    pass(10 * unfoldsAfter);
    expect(seen).toEqual([]);
    head.hold(why, false);
    pass(foldsAfter);
    expect(seen).toEqual([true]);
  },
);

test('on a low page open details do not keep the head, but nothing unfolds over them', () => {
  const { head, seen, layOut } = busySession();
  head.hold('details', true);
  head.page(true);
  layOut(300);
  pass(foldsAfter);
  expect(seen).toEqual([true]);
  layOut(0);
  pass(10 * unfoldsAfter);
  expect(seen).toEqual([true]);
  head.hold('details', false);
  pass(unfoldsAfter);
  expect(seen).toEqual([true, false]);
});

test('a hold that begins just before the change stops it', () => {
  const { head, seen, layOut } = busySession();
  layOut(300);
  pass(foldsAfter - 1);
  head.hold('typing', true);
  pass(unfoldsAfter);
  expect(seen).toEqual([]);
});

test('stays as it is with usual letters and no request, and with nothing to fold', () => {
  const { head, seen, layOut } = busySession();
  head.allow(false);
  layOut(500);
  pass(unfoldsAfter);
  head.allow(true);
  for (const part of ['project', 'tasks', 'sites'] as const) head.part(part, 0);
  pass(unfoldsAfter);
  expect(seen).toEqual([]);
});
