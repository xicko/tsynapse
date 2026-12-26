import type { Terminal } from '@tsynapse/api';

import { arrangePanes, changePane, dropPane, mostViews, showPanes, type Pane } from './panes';

const createTerminal = (id: string): Terminal => ({
  id,
  nodeId: 'desk',
  createdAt: '2026-01-02T03:04:05Z',
});
const show = (...ids: string[]) =>
  ids.reduce<readonly Pane[]>((panes, id) => showPanes(panes, [createTerminal(id)]), []);
const idsOf = (panes: readonly Pane[]) => panes.map(({ terminal }) => terminal.id);

test('a terminal is added once, and showing it again makes it the newest', () => {
  const panes = show('a', 'b', 'a');
  expect(idsOf(panes)).toEqual(['b', 'a']);
  expect(showPanes(panes, [createTerminal('a')])).toBe(panes);
});

test('only the newest ones have a view, and no terminal is given up', () => {
  const { viewed, kept } = arrangePanes(show('d', 'a', 'c', 'b', 'e'));
  expect(mostViews).toBe(3);
  expect(idsOf(viewed)).toEqual(['b', 'c', 'e']);
  expect(idsOf(kept)).toEqual(['a', 'd']);
});

test('the order of the views does not depend on which one was shown last', () => {
  expect(idsOf(arrangePanes(show('a', 'b', 'c')).viewed)).toEqual(
    idsOf(arrangePanes(show('a', 'b', 'c', 'a')).viewed),
  );
});

test('an ended terminal stays while it is looked at and goes with the next one', () => {
  const ended = changePane(show('a', 'b'), 'b', { ended: true });
  expect(idsOf(ended)).toEqual(['a', 'b']);
  expect(idsOf(showPanes(ended, [createTerminal('a')]))).toEqual(['a']);
});

test('an ended terminal beside another one stays, and nothing is asked for twice', () => {
  const beside = [createTerminal('b'), createTerminal('a')];
  const ended = changePane(show('a', 'b', 'c'), 'b', { ended: true });
  const panes = showPanes(ended, beside);
  expect(idsOf(panes)).toEqual(['c', 'b', 'a']);
  expect(showPanes(panes, beside)).toBe(panes);
  expect(showPanes(panes, [])).toBe(panes);
});

test('a title belongs to one terminal, and a closed one is dropped', () => {
  const panes = changePane(show('a', 'b'), 'a', { title: 'vim' });
  expect(panes.map(({ title }) => title)).toEqual(['vim', '']);
  expect(idsOf(dropPane(panes, 'a'))).toEqual(['b']);
});
