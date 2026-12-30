import { fireEvent, screen } from '@testing-library/react-native';
import { Quote, Scale, Split } from '@tamagui/lucide-icons';

import { boxOf } from '../components/measured';
import { QuietButton } from '../components/quiet-button';
import { showMenu } from '../menu/show-menu';
import { inTheme, renderThemed } from '../testing/render';

import { QuietActions, type QuietAction } from './quiet-actions';

jest.mock('../components/measured', () => ({ boxOf: jest.fn() }));
jest.mock('../menu/show-menu', () => ({ showMenu: jest.fn() }));

const nothing = jest.fn();
const goOn = jest.fn();

const quote: QuietAction = { name: 'quote', words: 'Quote', icon: Quote, run: nothing };
const fork: QuietAction = {
  name: 'fork',
  words: 'Continue',
  label: 'Continue in a new session',
  icon: Split,
  run: goOn,
};
const opinion: QuietAction = {
  name: 'opinion',
  words: 'Opinion',
  icon: Scale,
  disabled: true,
  run: nothing,
};

function layOut(room: number, actions: readonly QuietAction[]) {
  const widths = [room, 80, ...actions.map(() => 80), 44];
  jest.mocked(boxOf).mockImplementation(() => {
    const width = widths.shift() ?? room;
    return { left: 0, top: 0, width, height: 44 };
  });
  renderThemed(
    <QuietActions more="More for this answer" actions={actions}>
      <QuietButton icon={Quote} onPress={nothing}>
        Copy
      </QuietButton>
    </QuietActions>,
  );
}

const button = (name: string) => screen.queryByRole('button', { name });

beforeEach(() => jest.clearAllMocks());

test('a wide row shows everything and no menu', () => {
  layOut(320, [quote, fork, opinion]);
  expect(screen.getAllByRole('button')).toHaveLength(4);
  expect(button('More for this answer')).toBeNull();
});

test('what does not fit is in the menu, with its full name', () => {
  layOut(250, [quote, fork, opinion]);
  expect(button('Copy')).toBeOnTheScreen();
  expect(button('Quote')).toBeOnTheScreen();
  expect(button('Continue in a new session')).toBeNull();
  expect(button('Opinion')).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'More for this answer' }));
  const [title, items] = jest.mocked(showMenu).mock.lastCall ?? [];
  expect(title).toBe('More for this answer');
  expect(items).toEqual([
    { name: 'fork', label: 'Continue in a new session', icon: Split, run: goOn },
  ]);
});

test('what belongs into the menu is there, however wide the row is', () => {
  layOut(900, [quote, { ...fork, inMenu: true }]);
  expect(button('Quote')).toBeOnTheScreen();
  expect(button('Continue in a new session')).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'More for this answer' }));
  const [, items] = jest.mocked(showMenu).mock.lastCall ?? [];
  expect(items).toEqual([expect.objectContaining({ name: 'fork' })]);
});

test('a menu with nothing that can be done cannot be opened', () => {
  layOut(210, [quote, opinion]);
  expect(button('Quote')).toBeOnTheScreen();
  expect(button('More for this answer')).toBeDisabled();
});

test('a short word keeps the full name for screen readers', () => {
  layOut(320, [quote, fork]);
  expect(screen.getByText('Continue')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Continue in a new session' }));
  expect(goOn).toHaveBeenCalledTimes(1);
});

test('a button that knows its other words keeps its place when they change', () => {
  const read: QuietAction = {
    name: 'read',
    words: 'Read aloud',
    others: ['Read aloud', 'Stop'],
    icon: Quote,
    run: nothing,
  };
  layOut(320, [read, fork]);
  const measured = jest.mocked(boxOf).mock.calls.length;
  screen.rerender(
    inTheme(
      <QuietActions more="More for this answer" actions={[{ ...read, words: 'Stop' }, fork]} />,
    ),
  );
  expect(button('Stop')).toBeOnTheScreen();
  expect(boxOf).toHaveBeenCalledTimes(measured);
});
