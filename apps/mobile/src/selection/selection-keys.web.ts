import { useIsFocused } from 'expo-router';
import { use, useEffect, useEffectEvent } from 'react';

import { isCovered, isTyping } from '@/keyboard/free-keys';
import { isKey } from '@/keyboard/which-key';
import { HasKeyboard } from '@/navigation/details/side';

import type { SelectionKeys } from './selection-keys';

function actionOf(event: KeyboardEvent, keys: SelectionKeys): (() => void) | undefined {
  const { key, altKey, ctrlKey, metaKey, shiftKey, repeat } = event;
  if (altKey || shiftKey || repeat) return undefined;
  if (ctrlKey || metaKey) return isKey(event, 'a') ? keys.chooseAll : undefined;
  if (key === 'Escape') return keys.clear;
  return key === 'Delete' || key === 'Backspace' ? keys.remove : undefined;
}

export function useSelectionKeys(keys: SelectionKeys): void {
  const isActive = use(HasKeyboard);
  const inFront = useIsFocused() && isActive;
  const follow = useEffectEvent((event: KeyboardEvent) => {
    if (event.defaultPrevented || isTyping(event.target) || isCovered()) return;
    const action = actionOf(event, keys);
    if (!action) return;
    event.preventDefault();
    action();
  });
  useEffect(() => {
    if (!inFront) return undefined;
    const onKeyDown = (event: KeyboardEvent) => follow(event);
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [inFront]);
}
