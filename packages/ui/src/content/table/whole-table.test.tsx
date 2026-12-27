import { fireEvent, screen } from '@testing-library/react-native';

import { inTheme, renderThemed } from '../../testing/render';

import type { Column } from './columns';
import { WholeTable } from './whole-table';

type Computer = { readonly id: string; readonly name: string; readonly files: number | undefined };

const columns: readonly Column<Computer>[] = [
  { key: 'name', title: 'Name', value: ({ name }) => name },
  { key: 'files', title: 'Files', value: ({ files }) => files, numeric: true },
];

const computer = (name: string, files?: number): Computer => ({ id: name, name, files });

const some = [
  computer('desk 10', 1_200),
  computer('Desk 2'),
  computer('attic', 0),
  computer('Émile', 90),
];

const table = (rows: readonly Computer[], more: object = {}) => (
  <WholeTable
    label="Computers"
    columns={columns}
    rows={rows}
    keyOf={({ id }) => id}
    empty="No computer yet"
    onPress={jest.fn()}
    {...more}
  />
);

const around = /^(Name|Files|Retry|Page \d+|Previous page|Next page)$/;

const shown = () =>
  screen
    .queryAllByRole('button')
    .map((button) => button.props['aria-label'] as string | undefined)
    .filter((name = 'Retry') => !around.test(name));

const nameOf = (row = '') => row.split(',')[0];

const sortBy = (name: string) => fireEvent.press(screen.getByRole('button', { name }));

test('words sort as people read them, numbers by size, and what is missing stays last', () => {
  renderThemed(table(some));
  expect(shown()).toEqual([
    'desk 10, Files: 1,200',
    'Desk 2',
    'attic, Files: 0',
    'Émile, Files: 90',
  ]);
  sortBy('Name');
  expect(shown().map(nameOf)).toEqual(['attic', 'Desk 2', 'desk 10', 'Émile']);
  sortBy('Files');
  expect(shown().map(nameOf)).toEqual(['desk 10', 'Émile', 'attic', 'Desk 2']);
  sortBy('Files');
  expect(shown().map(nameOf)).toEqual(['attic', 'Émile', 'desk 10', 'Desk 2']);
});

test('new data leaves the reader on the page, and another order begins at the first one', () => {
  const many = (count: number) =>
    Array.from({ length: count }, (_, index) => computer(`Desk ${index + 1}`, index));
  const { rerender } = renderThemed(table(many(25), { pageSize: 10 }));
  fireEvent.press(screen.getByRole('button', { name: 'Page 3' }));
  expect(shown()).toHaveLength(5);
  rerender(inTheme(table(many(27), { pageSize: 10 })));
  expect(shown()).toHaveLength(7);
  rerender(inTheme(table(many(12), { pageSize: 10 })));
  expect(shown()).toEqual(['Desk 11, Files: 10', 'Desk 12, Files: 11']);
  sortBy('Files');
  expect(shown()[0]).toBe('Desk 12, Files: 11');
});

test('a pressed row says which one it was, after sorting too', () => {
  const onPress = jest.fn();
  renderThemed(table(some, { onPress, sortedBy: { key: 'files', descending: true } }));
  fireEvent.press(screen.getByRole('button', { name: /^Émile/ }));
  expect(onPress.mock.calls).toEqual([[some[3]]]);
});

test('a row that cannot be pressed is no button and still says everything', () => {
  const canPress = ({ files }: Computer) => files !== 0;
  renderThemed(table(some, { canPress }));
  expect(shown().map(nameOf)).toEqual(['desk 10', 'Desk 2', 'Émile']);
  expect(screen.getByLabelText('attic, Files: 0')).toBeOnTheScreen();
});

test('a problem never claims that there is nothing, and rows that are known stay', () => {
  const onRetry = jest.fn();
  const { rerender } = renderThemed(table([], { problem: 'The hub is away', onRetry }));
  expect(screen.getByRole('alert')).toHaveTextContent('The hub is away');
  expect(screen.queryByText('No computer yet')).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(onRetry).toHaveBeenCalledTimes(1);
  rerender(inTheme(table(some, { problem: 'The hub is away', onRetry })));
  expect(shown()).toHaveLength(4);
  expect(screen.getByText('The hub is away')).toBeOnTheScreen();
  rerender(inTheme(table([], { busy: true })));
  expect(screen.queryByText('No computer yet')).toBeNull();
});
