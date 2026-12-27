import { TrueSheet } from '@lodev09/react-native-true-sheet';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { Dimensions } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';
import { useState } from 'react';
import { Text } from 'tamagui';

import { BottomSheet } from '../components/bottom-sheet';
import { ConfirmSheet } from '../components/confirm-sheet';
import { SheetButton, SheetButtons } from '../components/sheet-buttons';
import { TextField } from '../components/text-field';
import { renderThemed } from '../testing/render';
import { showToast } from '../toast/current-toast';
import { SheetHost, SheetList, SheetManager, ToastsAboveSheets } from './index';

jest.mock('react-native-reanimated', () => {
  const actual = jest.requireActual<object>('react-native-reanimated');
  const calm = { value: jest.fn(() => false), enumerable: true };
  return Object.create(actual, { useReducedMotion: calm }) as object;
});

const dismiss = jest.spyOn(TrueSheet.prototype, 'dismiss');
const id = 'menu-sheet';

function Letter() {
  return (
    <BottomSheet id={id} title="A letter">
      <SheetButtons>
        <SheetButton icon="agree" onPress={() => void SheetManager.hide(id)}>
          Done
        </SheetButton>
      </SheetButtons>
      <Text>Dear reader</Text>
    </BottomSheet>
  );
}

function Rows() {
  return (
    <BottomSheet id={id} title="Rows" scrolls={false}>
      <SheetList
        testID="rows"
        data={['one', 'two']}
        renderItem={({ item }) => <Text>{item}</Text>}
      />
    </BottomSheet>
  );
}

function Name() {
  const [name, setName] = useState('desk');
  return (
    <BottomSheet id={id} title="Rename">
      <TextField label="Name" value={name} onChangeText={setName} />
    </BottomSheet>
  );
}

function Form() {
  return (
    <BottomSheet id={id} title="A form" fillsPhone>
      <Text>Many fields</Text>
    </BottomSheet>
  );
}

function open(Sheet = Letter) {
  const { unmount } = renderThemed(
    <>
      <SheetHost sheets={{ [id]: Sheet, 'confirm-sheet': ConfirmSheet }} />
      <ToastsAboveSheets />
    </>,
  );
  const closed = jest.fn();
  act(() => void SheetManager.show(id).then(closed));
  return { closed, unmount };
}

const sheet = () => screen.getByTestId(id);

beforeEach(() => jest.clearAllMocks());

test.each([
  ['moves', false],
  ['stands still with less motion', true],
])('%s when it opens and closes', async (_, isCalm) => {
  jest.mocked(useReducedMotion).mockReturnValue(isCalm);
  const { closed } = open();
  expect(sheet()).toHaveProp('initialDetentAnimated', !isCalm);
  fireEvent.press(screen.getByText('Done'));
  await waitFor(() => expect(closed).toHaveBeenCalledTimes(1));
  expect(dismiss).toHaveBeenCalledWith(!isCalm);
  expect(screen.queryByText('Dear reader')).toBeNull();
});

test('a pull does not take typed text along without a yes', async () => {
  const { closed } = open(Name);
  expect(sheet()).toHaveProp('dismissible', true);
  fireEvent.changeText(screen.getByLabelText('Name'), 'desktop');
  expect(sheet()).toHaveProp('dismissible', false);
  fireEvent(sheet(), 'dismissAttempt');
  fireEvent.press(await screen.findByText('Cancel'));
  await waitFor(() => expect(screen.queryByText('Discard what you typed?')).not.toBeOnTheScreen());
  expect(screen.getByLabelText('Name')).toHaveProp('value', 'desktop');
  expect(closed).not.toHaveBeenCalled();
  fireEvent(sheet(), 'dismissAttempt');
  fireEvent.press(await screen.findByText('Discard'));
  await waitFor(() => expect(closed).toHaveBeenCalledTimes(1));
});

test('a field that got its first text back holds nothing', () => {
  open(Name);
  fireEvent.changeText(screen.getByLabelText('Name'), 'desktop');
  fireEvent.changeText(screen.getByLabelText('Name'), 'desk');
  expect(sheet()).toHaveProp('dismissible', true);
});

test('is gone after somebody pulled it away, and can open again', async () => {
  const { closed } = open();
  fireEvent(sheet(), 'didDismiss');
  await waitFor(() => expect(closed).toHaveBeenCalledTimes(1));
  expect(screen.queryByText('Dear reader')).toBeNull();
  expect(dismiss).not.toHaveBeenCalled();
  act(() => void SheetManager.show(id));
  expect(screen.getByText('Dear reader')).toBeOnTheScreen();
});

test('goes at once with the page below it, and whoever opened it goes on', async () => {
  const { closed, unmount } = open();
  unmount();
  expect(dismiss).toHaveBeenCalledWith(false);
  await waitFor(() => expect(closed).toHaveBeenCalledWith(undefined));
});

test('is taken out also when the phone cannot close it', async () => {
  dismiss.mockRejectedValueOnce(new Error('no window'));
  const { closed } = open();
  fireEvent.press(screen.getByText('Done'));
  await waitFor(() => expect(closed).toHaveBeenCalledTimes(1));
  expect(screen.queryByText('Dear reader')).toBeNull();
});

test('keeps its buttons below what scrolls', () => {
  open();
  expect(screen.getAllByText(/Dear|Done/).map(({ props }) => props.children as string)).toEqual([
    'Dear reader',
    'Done',
  ]);
});

test.each([
  ['fills a phone and cannot be pulled away by mistake', 390, { detents: [1], draggable: false }],
  ['is as high as what is in it in a wide window', 840, { detents: ['auto'] }],
])('a long form %s', (_, width, form) => {
  const usual = Dimensions.get('window');
  Dimensions.set({ window: { ...usual, width } });
  open(Form);
  expect(sheet().props).toMatchObject(form);
  act(() => Dimensions.set({ window: usual }));
});

test('hands its own list to the sheet', () => {
  open(Rows);
  const { current } = (sheet().props as { scrollableRef: { current: unknown } }).scrollableRef;
  expect(current).toHaveProperty('scrollToOffset');
});

test('says the name of a held button inside of itself', () => {
  open();
  const currentTarget = {
    getBoundingClientRect: () => ({ left: 0, top: 0, width: 44, height: 44 }),
  };
  const close = screen.getByRole('button', { name: 'Close' });
  fireEvent(close, 'pressIn', { currentTarget });
  fireEvent(close, 'longPress', { currentTarget: null });
  expect(within(sheet()).queryByText('Close', { includeHiddenElements: true })).not.toBeNull();
});

test('leaves its buttons free when a message comes', () => {
  open();
  act(() => {
    showToast({ title: 'Not saved' });
  });
  expect(within(screen.getByTestId('toast-place-top')).getByText('Not saved')).toBeOnTheScreen();
});
