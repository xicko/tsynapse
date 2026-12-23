import { RowButton } from '@tsynapse/ui';
import { Text } from 'tamagui';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { SelectionBar, selectionMenu } from './selection-bar';
import { useSelection } from './use-selection';

const mockFocus = { here: true };
const opened = jest.fn();
const removed = jest.fn();

jest.mock('expo-router', () => ({ useIsFocused: () => mockFocus.here }));

const names = ['one', 'two', 'three', 'four', 'five'];

function List({ shown }: { readonly shown?: string }) {
  const selection = useSelection(
    names.map((name) => [name]),
    shown,
  );
  const remove = () => {
    removed(selection.ids);
    selection.clear();
  };
  const actions = [{ name: 'delete', label: 'Delete', danger: true, run: remove }];
  return (
    <>
      {selection.choosing ? <SelectionBar selection={selection} actions={actions} /> : <input />}
      {names.map((name) => (
        <RowButton
          key={name}
          title={name}
          shown={selection.choosing ? undefined : name === shown}
          chosen={selection.isChosen([name])}
          actions={selection.choosing ? selectionMenu(selection, actions) : []}
          onPress={(event) => {
            if (!selection.takesPress(event, [name])) opened(name);
          }}
        >
          <Text>{name}</Text>
        </RowButton>
      ))}
    </>
  );
}

const rowOf = (name: string) => {
  const found = Array.from(document.querySelectorAll('button')).find(
    ({ textContent }) => textContent === name,
  );
  if (!found) throw new Error(`there is no row ${name}`);
  return found;
};
const click = (name: string, keys: MouseEventInit = {}) =>
  doing(() => rowOf(name).dispatchEvent(new MouseEvent('click', { ...keys, bubbles: true })));
const press = (key: string, keys: KeyboardEventInit = {}, target: Element = document.body) =>
  doing(() =>
    target.dispatchEvent(
      new KeyboardEvent('keydown', { key, ...keys, bubbles: true, cancelable: true }),
    ),
  );
const chosen = () =>
  Array.from(document.querySelectorAll('[role=checkbox][aria-checked=true]')).map(
    ({ textContent }) => textContent,
  );
const count = () => document.querySelector('[role=status]')?.textContent;

beforeEach(() => {
  mockFocus.here = true;
  opened.mockReset();
  removed.mockReset();
});

test('a click opens a row until one is chosen, then it chooses', async () => {
  const remove = await drawInBrowser(<List />);
  await click('two');
  expect(opened).toHaveBeenCalledWith('two');
  expect(count()).toBeUndefined();
  await click('two', { metaKey: true });
  await click('four');
  expect(chosen()).toEqual(['two', 'four']);
  expect(count()).toBe('2 selected');
  await click('two');
  await click('four', { ctrlKey: true });
  expect(count()).toBeUndefined();
  expect(opened).toHaveBeenCalledTimes(1);
  await remove();
});

test('the row that is shown beside the list belongs to the selection', async () => {
  const remove = await drawInBrowser(<List shown="two" />);
  await click('four', { shiftKey: true });
  expect(chosen()).toEqual(['two', 'three', 'four']);
  await press('Escape');
  expect(chosen()).toEqual([]);
  await click('five', { metaKey: true });
  expect(chosen()).toEqual(['two', 'five']);
  await press('Escape');
  await click('two', { metaKey: true });
  expect(chosen()).toEqual(['two']);
  await remove();
});

test('the keys choose all and delete, and stay away from other pages and from a text', async () => {
  const remove = await drawInBrowser(<List />);
  await press('a', { metaKey: true });
  expect(count()).toBeUndefined();
  await click('one', { metaKey: true });
  await press('a', { ctrlKey: true });
  expect(count()).toBe('5 selected');
  await click('three');
  await press('Delete');
  expect(removed).toHaveBeenCalledWith(['one', 'two', 'four', 'five']);
  await press('Delete');
  expect(removed).toHaveBeenCalledTimes(1);
  await remove();

  mockFocus.here = false;
  const removeHidden = await drawInBrowser(<List />);
  await click('one', { metaKey: true });
  await press('Backspace');
  expect(removed).toHaveBeenCalledTimes(1);
  await removeHidden();
});

test('delete on a chosen row that has the focus deletes the selection once', async () => {
  const remove = await drawInBrowser(<List />);
  await click('one', { metaKey: true });
  await click('two');
  await press('Delete', {}, rowOf('two'));
  expect(removed.mock.calls).toEqual([[['one', 'two']]]);
  await remove();
});
