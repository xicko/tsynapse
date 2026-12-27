import { renderHook } from '@testing-library/react-native';
import { createElement, type PropsWithChildren } from 'react';

import { useShortcut } from '@/keyboard/use-shortcut';
import { HasKeyboard } from '@/navigation/details/side';

import { useShownKey } from './use-shown-key';

jest.mock('@/keyboard/use-shortcut');

test.each([true, false])(
  'of two chats side by side only the one with the keyboard hears the key: %s',
  (hasKeyboard) => {
    const wrapper = ({ children }: PropsWithChildren) =>
      createElement(HasKeyboard, { value: hasKeyboard }, children);
    renderHook(() => useShownKey(true), { wrapper });
    expect(useShortcut).toHaveBeenLastCalledWith('o', expect.any(Function), {
      enabled: hasKeyboard,
    });
  },
);
