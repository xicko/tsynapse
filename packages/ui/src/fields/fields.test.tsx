import { fireEvent, screen } from '@testing-library/react-native';
import { useState } from 'react';

import { IconButton } from '../components/icon-button';
import { X } from '@tamagui/lucide-icons';
import { holdsTypedText } from '../components/typed-texts';
import { renderThemed } from '../testing/render';
import { FieldWithEnd } from './field-with-end';
import { SecretField } from './secret-field';
import { TextBox } from './text-box';

const mockBeginLine = jest.fn();
let mockIsFree = true;
jest.mock('../components/new-line', () => ({
  beginLine: () => mockBeginLine() as unknown,
  ctrlJIsFree: () => mockIsFree,
}));

type KeyProps = {
  readonly key: string;
  readonly code?: string;
  readonly ctrlKey?: boolean;
  readonly metaKey?: boolean;
  readonly shiftKey?: boolean;
  readonly isComposing?: boolean;
};

const press = (label: string, nativeEvent: KeyProps) => {
  const preventDefault = jest.fn();
  fireEvent(screen.getByLabelText(label), 'keyPress', { nativeEvent, preventDefault });
  return preventDefault;
};

test('a text of several lines is sent with Enter and Ctrl, and Enter alone starts a line', () => {
  const onSubmit = jest.fn();
  renderThemed(<TextBox label="Message" value="Milk" minH={44} onSubmit={onSubmit} />);
  expect(press('Message', { key: 'Enter' })).not.toHaveBeenCalled();
  expect(onSubmit).not.toHaveBeenCalled();
  expect(press('Message', { key: 'Enter', ctrlKey: true })).toHaveBeenCalled();
  press('Message', { key: 'Enter', metaKey: true });
  expect(onSubmit).toHaveBeenCalledTimes(2);
});

test('a word that is still being written is not sent', () => {
  const onSubmit = jest.fn();
  renderThemed(<TextBox label="Message" value="Milk" minH={44} onSubmit={onSubmit} />);
  const prevented = press('Message', { key: 'Enter', ctrlKey: true, isComposing: true });
  expect(prevented).not.toHaveBeenCalled();
  expect(onSubmit).not.toHaveBeenCalled();
});

describe('Ctrl+J', () => {
  beforeEach(() => {
    mockIsFree = true;
    mockBeginLine.mockClear();
    renderThemed(<TextBox label="Message" value="Milk" minH={44} />);
  });

  test.each([
    ['in Latin letters', { key: 'j', code: 'KeyJ' }],
    ['in Cyrillic letters', { key: 'о', code: 'KeyJ' }],
    ['where J has another place', { key: 'j', code: 'KeyC' }],
  ])('begins a line %s', (_name, pressed) => {
    expect(press('Message', { ...pressed, ctrlKey: true })).toHaveBeenCalled();
    expect(mockBeginLine).toHaveBeenCalledTimes(1);
  });

  test.each([
    ['another letter at its place', { key: 'h', code: 'KeyJ', ctrlKey: true }],
    ['with Shift', { key: 'J', code: 'KeyJ', ctrlKey: true, shiftKey: true }],
    ['without Ctrl', { key: 'j', code: 'KeyJ' }],
  ])('is not %s', (_name, pressed) => {
    expect(press('Message', pressed)).not.toHaveBeenCalled();
    expect(mockBeginLine).not.toHaveBeenCalled();
  });

  test('stays with the browser where it opens the downloads', () => {
    mockIsFree = false;
    expect(press('Message', { key: 'j', code: 'KeyJ', ctrlKey: true })).not.toHaveBeenCalled();
    expect(mockBeginLine).not.toHaveBeenCalled();
  });
});

test('a list above the field gets its keys first, but none with a modifier', () => {
  const takesKey = jest.fn((key: string) => key === 'ArrowUp');
  renderThemed(<TextBox label="Message" value="/co" minH={44} takesKey={takesKey} />);
  expect(press('Message', { key: 'ArrowUp' })).toHaveBeenCalled();
  expect(press('Message', { key: 'a' })).not.toHaveBeenCalled();
  expect(press('Message', { key: 'ArrowUp', ctrlKey: true })).not.toHaveBeenCalled();
  expect(takesKey.mock.calls).toEqual([['ArrowUp'], ['a']]);
});

type TypedProps = { readonly isDraft: boolean };

function Typed({ isDraft }: TypedProps) {
  const [text, setText] = useState('');
  return (
    <TextBox isDraft={isDraft} label="Message" value={text} onChangeText={setText} minH={44} />
  );
}

test.each([
  ['a text that only the field holds', false, true],
  ['a draft that is kept elsewhere', true, false],
])('%s is known as typed: %s', (_kind, isDraft, isKnown) => {
  renderThemed(<Typed isDraft={isDraft} />);
  fireEvent.changeText(screen.getByLabelText('Message'), 'Milk');
  expect(holdsTypedText()).toBe(isKnown);
});

test('one line is sent with Enter, and its button and its field are found by name', () => {
  const onSubmit = jest.fn();
  renderThemed(
    <FieldWithEnd
      label="Command"
      error="Not a command"
      value="ls"
      onSubmit={onSubmit}
      end={<IconButton label="Send" icon={X} onPress={onSubmit} />}
    />,
  );
  expect(screen.getByText('Not a command')).toBeOnTheScreen();
  expect(screen.getByLabelText('Command').props.accessibilityHint).toBe('Not a command');
  fireEvent(screen.getByLabelText('Command'), 'submitEditing');
  fireEvent.press(screen.getByRole('button', { name: 'Send' }));
  expect(onSubmit).toHaveBeenCalledTimes(2);
});

function Secret() {
  const [secret, setSecret] = useState('');
  return <SecretField label="Password" value={secret} onChangeText={setSecret} />;
}

test('a secret is shown only on request, and hidden again for the next one', () => {
  renderThemed(<Secret />);
  const field = () => screen.getByLabelText('Password');
  const show = () => screen.getByRole('button', { name: 'Show what is typed' });
  expect(show()).toBeDisabled();
  fireEvent.changeText(field(), '2580');
  expect(field().props.secureTextEntry).toBe(true);
  fireEvent.press(show());
  expect(field().props.secureTextEntry).toBe(false);
  expect(screen.getByRole('button', { name: 'Hide what is typed' })).toBeEnabled();
  fireEvent.changeText(field(), '');
  fireEvent.changeText(field(), '1470');
  expect(field().props.secureTextEntry).toBe(true);
});
