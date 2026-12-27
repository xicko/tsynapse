import { fireEvent, screen, userEvent } from '@testing-library/react-native';
import { Image, Linking } from 'react-native';

import { ProgressBar } from '../components/progress-bar';
import { inTheme, renderThemed } from '../testing/render';

import { Accordion } from './accordion';
import { Avatar, initialsOf } from './avatar';
import { Fold } from './fold';
import { isSafeAddress, Link } from './link';
import { ProgressRing } from './progress-ring';
import { moreWords, ShowMore } from './show-more';
import { SkeletonCard } from './skeleton-card';
import { SkeletonRows } from './skeleton-rows';
import { LoadingShape } from './skeleton';

test.each([
  ['Sam Lee', 'SL'],
  ['  sam  van  lee ', 'SL'],
  ['desk', 'D'],
  ['👩🏽‍💻 Đặng', 'Đ'],
  ['<b>bold</b>', 'B'],
  ['王秀英', '王'],
  ['🦊', ''],
  ['', ''],
])('the letters of %p are %p', (name, letters) => {
  expect(initialsOf(name)).toBe(letters);
});

const letters = () => screen.queryByText('SL', { includeHiddenElements: true });

test('a picture hides the letters, until it fails or is taken away', () => {
  const sam = (picture?: string) => <Avatar name="Sam Lee" picture={picture} />;
  const { rerender } = renderThemed(sam('https://example.com/a.png'));
  expect(letters()).not.toBeOnTheScreen();
  fireEvent(screen.UNSAFE_getByType(Image), 'error');
  expect(letters()).toBeOnTheScreen();
  rerender(inTheme(sam('https://example.com/b.png')));
  fireEvent(screen.UNSAFE_getByType(Image), 'load');
  expect(letters()).not.toBeOnTheScreen();
  rerender(inTheme(sam()));
  expect(letters()).toBeOnTheScreen();
});

const showLines = (lines: number) =>
  lines === 1 ? 'Show 1 more line' : `Show ${lines} more lines`;

test('more is counted in words', () => {
  expect(moreWords(undefined)).toBe('Show more');
  expect(moreWords(1_284)).toBe('Show 1,284 more');
  expect(moreWords(1, 1, showLines)).toBe('Show 1 more line');
  expect(moreWords(90, 40, showLines)).toBe('Show 40 more lines (90 left)');
  expect(moreWords(60, 40)).toBe('Show 40 more (60 left)');
  expect(moreWords(20, 40)).toBe('Show 20 more');
});

test('more that can be hidden again says whether it is open and what it belongs to', () => {
  const nothing = () => undefined;
  renderThemed(<ShowMore open more={12} of="desk" onPress={nothing} />);
  expect(screen.getByRole('button', { name: 'Show less, desk' })).toBeExpanded();
});

test.each([
  ['https://example.com/a', true],
  ['HTTP://example.com', true],
  ['mailto:jo@example.com', true],
  ['/settings', true],
  ['//example.com', false],
  ['javascript:alert(1)', false],
  [' javascript:alert(1)', false],
  ['data:text/html,hello', false],
  ['file:///etc/hosts', false],
  ['intent://example', false],
])('the address %p may be opened: %p', (address, safe) => {
  expect(isSafeAddress(address)).toBe(safe);
});

test('a link opens a good address and never a bad one', async () => {
  const open = jest.spyOn(Linking, 'openURL').mockResolvedValue(undefined);
  renderThemed(
    <>
      <Link to="https://example.com/">Good</Link>
      <Link to="javascript:alert(1)">Bad</Link>
    </>,
  );
  await userEvent.press(screen.getByRole('link', { name: 'Bad' }));
  expect(open).not.toHaveBeenCalled();
  await userEvent.press(screen.getByRole('link', { name: 'Good' }));
  expect(open.mock.calls).toEqual([['https://example.com/']]);
});

const parts = [
  { value: 'one', title: 'One', children: 'First words' },
  { value: 'two', title: 'Two', children: 'Second words' },
  { value: 'off', title: 'Off', disabled: true, children: 'Hidden words' },
];
const head = (name: string) => screen.getByRole('button', { name });

test('an accordion has one open part, and an open one can be closed', async () => {
  renderThemed(<Accordion parts={parts} startsOpen={['one']} />);
  expect(head('One')).toBeExpanded();
  await userEvent.press(head('Two'));
  expect(head('One')).toBeCollapsed();
  expect(head('Two')).toBeExpanded();
  await userEvent.press(head('Off'));
  expect(head('Off')).toBeCollapsed();
  await userEvent.press(head('Two'));
  expect(head('Two')).toBeCollapsed();
});

test('an accordion for several keeps the others open', async () => {
  renderThemed(<Accordion several parts={parts} />);
  await userEvent.press(head('One'));
  await userEvent.press(head('Two'));
  expect(head('One')).toBeExpanded();
  expect(head('Two')).toBeExpanded();
});

test('a fold opens by itself, and only says so when it is held from outside', async () => {
  const toggle = jest.fn();
  renderThemed(
    <>
      <Fold head="Free">{null}</Fold>
      <Fold open={false} head="Held" onToggle={toggle}>
        {null}
      </Fold>
    </>,
  );
  await userEvent.press(head('Free'));
  expect(head('Free')).toBeExpanded();
  await userEvent.press(head('Held'));
  expect(head('Held')).toBeCollapsed();
  expect(toggle).toHaveBeenCalledWith(true);
});

test('progress without a known end is busy and names no value', () => {
  renderThemed(
    <>
      <ProgressBar percent={undefined} label="Bar" />
      <ProgressRing percent={undefined} label="Ring" />
      <ProgressRing percent={142} label="Too much" />
    </>,
  );
  for (const label of ['Bar', 'Ring']) {
    const part = screen.getByLabelText(label);
    expect(part).toBeBusy();
    expect(part.props['aria-valuenow']).toBeUndefined();
  }
  expect(screen.getByLabelText('Too much')).toHaveAccessibilityValue({ now: 100 });
});

test('a shape is one thing that loads, and nothing in it can be read', () => {
  renderThemed(
    <>
      <SkeletonRows heading icon end={48} label="Loading devices" />
      <LoadingShape label="Loading todos">
        <SkeletonCard lines={['$4', '$2']} buttons={2} />
      </LoadingShape>
    </>,
  );
  const shapes = screen.getAllByRole('status', { busy: true });
  expect(shapes.map(({ props }) => props['aria-label'] as string)).toEqual([
    'Loading devices',
    'Loading todos',
  ]);
  expect(screen.queryAllByText(/\S/)).toHaveLength(0);
});
