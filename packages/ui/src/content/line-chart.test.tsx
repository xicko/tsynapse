import { fireEvent, screen } from '@testing-library/react-native';

import { inTheme, renderThemed } from '../testing/render';
import { LineChart, type Line } from './line-chart';

beforeAll(() => Promise.all([import('./chart/drawn-line-chart'), import('./table/whole-table')]));

const at = (minute: number) => new Date(2026, 11, 26, 12, minute).getTime();

const line = (name: string, ...values: readonly (number | undefined)[]): Line => ({
  name,
  points: values.map((value, index) => ({ at: at(index), value })),
});

const chart = (lines: readonly Line[], more: object = {}) => (
  <LineChart
    label="Network"
    lines={lines}
    format={(value) => `${value} KB`}
    empty="No values yet"
    {...more}
  />
);

const plot = () => screen.getByRole('slider', { name: 'Network' });
const drawn = () => screen.findByRole('slider', { name: 'Network' });
const said = () => plot().props['aria-valuetext'] as string;
const move = (actionName: string) =>
  fireEvent(plot(), 'accessibilityAction', { nativeEvent: { actionName } });

test('a screen reader hears the last values and goes through the others', async () => {
  const lines = [line('Received', 1, 2, 3), line('Sent', 9, undefined, 7)];
  const { rerender } = renderThemed(chart(lines));
  await drawn();
  expect(said()).toBe('12:02, Received 3 KB, Sent 7 KB');
  move('decrement');
  expect(said()).toBe('12:01, Received 2 KB');
  move('decrement');
  move('decrement');
  expect(said()).toBe('12:00, Received 1 KB, Sent 9 KB');
  rerender(inTheme(chart([line('Received', 1, 2, 3, 4)])));
  expect(said()).toBe('12:00, Received 1 KB');
});

test('a screen reader does not go through the numbers beside the lines', async () => {
  renderThemed(chart([line('Received', 1, 2, 3)]));
  await drawn();
  expect(screen.getByText('0 KB', { includeHiddenElements: true })).toBeOnTheScreen();
  expect(screen.queryAllByText(/^\d+ KB$/)).toEqual([]);
});

test('all values can be read as a table, the newest first', async () => {
  renderThemed(chart([line('Received', 1, 2, 3)]));
  await drawn();
  fireEvent.press(screen.getByRole('button', { name: 'Show as a table' }));
  expect(
    (await screen.findAllByLabelText(/^12:0\d, Received/)).map(
      (row) => row.props['aria-label'] as string,
    ),
  ).toEqual(['12:02, Received: 3 KB', '12:01, Received: 2 KB', '12:00, Received: 1 KB']);
  expect(screen.queryByRole('slider')).toBeNull();
});

test('a problem never claims that there is nothing', async () => {
  const { rerender } = renderThemed(chart([], { problem: 'The hub is away' }));
  expect(await screen.findByText('The hub is away')).toBeOnTheScreen();
  expect(screen.queryByText('No values yet')).toBeNull();
  rerender(inTheme(chart([line('Received', 5)], { problem: 'The hub is away' })));
  expect(said()).toBe('12:00, Received 5 KB');
});
