import { fireEvent, screen } from '@testing-library/react-native';
import { useLayoutEffect } from 'react';
import { PixelRatio } from 'react-native';

import { inTheme, renderThemed } from '../testing/render';
import { Group } from './group';
import { InfoRow } from './info-row';
import { Row, SwitchRow } from './list';
import { boxOf } from './measured';
import { SheetButton, SheetButtons } from './sheet-buttons';

const mockShown = { count: 0 };

function MockPicture() {
  useLayoutEffect(() => {
    mockShown.count += 1;
    return () => {
      mockShown.count -= 1;
    };
  }, []);
  return null;
}

jest.mock('./measured', () => ({ boxOf: jest.fn() }));
jest.mock('../theme/pictures', () => ({
  pictures: new Proxy({}, { get: () => MockPicture }),
}));

const titleOf = (lines: number) => 22 * lines;
const buttonOf = (lines: number) => (lines === 1 ? 44 : 54);
const nothing = jest.fn();

type Lines = { readonly beside: number; readonly alone: number };

function layOut(width: number, { beside, alone }: Lines, heightOf = titleOf) {
  jest.mocked(boxOf).mockImplementation(() => ({
    left: 0,
    top: 0,
    width,
    height: heightOf(mockShown.count > 0 ? beside : alone),
  }));
}

const group = (title = 'Hub', detail = 'Reading…') => (
  <Group>
    <Row title={title} icon="hub" onPress={nothing} />
    <SwitchRow label="Wake on LAN" icon="power" value onChange={nothing} />
    <InfoRow title="Last backup" icon="backup" detail={detail} />
  </Group>
);

const buttons = (
  <SheetButtons>
    <SheetButton icon="later" onPress={nothing}>
      Later
    </SheetButton>
    <SheetButton icon="download" onPress={nothing}>
      Update now
    </SheetButton>
  </SheetButtons>
);

beforeEach(() => {
  jest.spyOn(PixelRatio, 'getFontScale').mockReturnValue(1);
});

test.each([
  ['every title fits beside its picture', 340, { beside: 1, alone: 1 }, 3],
  ['a title breaks only because of the pictures', 340, { beside: 2, alone: 1 }, 0],
  ['a title breaks without the pictures, too', 340, { beside: 2, alone: 2 }, 3],
  ['the group is too narrow for a value', 170, { beside: 1, alone: 1 }, 0],
])('when %s, %i wide, %j, a group shows %i pictures', (_, width, lines, shown) => {
  layOut(width, lines);
  renderThemed(group());
  expect(mockShown.count).toBe(shown);
});

test('a group looks again when it gets another width', () => {
  layOut(340, { beside: 2, alone: 1 });
  renderThemed(group());
  expect(mockShown.count).toBe(0);
  layOut(450, { beside: 1, alone: 1 });
  const layout = { x: 0, y: 0, width: 450, height: 200 };
  fireEvent(screen.getByText('Hub'), 'layout', { nativeEvent: { layout } });
  expect(mockShown.count).toBe(3);
});

test('a group looks again when a title changes, not when a value comes', () => {
  layOut(340, { beside: 1, alone: 1 });
  const { rerender } = renderThemed(group());
  layOut(340, { beside: 2, alone: 1 });
  rerender(inTheme(group('Hub', 'Today, 04:00, checked')));
  expect(mockShown.count).toBe(3);
  rerender(inTheme(group('A much longer title')));
  expect(mockShown.count).toBe(0);
});

test.each([
  ['fit in one line', { beside: 1, alone: 1 }, 2],
  ['break beside the pictures', { beside: 2, alone: 1 }, 0],
  ['break without them, too', { beside: 2, alone: 2 }, 0],
])('when the words of the buttons %s, %j, both show %i pictures', (_, lines, shown) => {
  layOut(300, lines, buttonOf);
  renderThemed(buttons);
  expect(mockShown.count).toBe(shown);
  expect(screen.getByRole('button', { name: 'Later' })).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Update now' })).toBeOnTheScreen();
});

test.each([
  [44, 2],
  [60, 0],
])('with large text on Android 14, a button %i high shows %i pictures', (height, shown) => {
  jest.spyOn(PixelRatio, 'getFontScale').mockReturnValue(1.3);
  layOut(300, { beside: 1, alone: 1 }, () => height);
  renderThemed(buttons);
  expect(mockShown.count).toBe(shown);
});
