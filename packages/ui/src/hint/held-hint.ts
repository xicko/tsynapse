import type { GestureResponderEvent } from 'react-native';

import { boxOf } from '../components/measured';
import { shownOnTop } from '../components/on-top';
import type { Box } from '../components/place-beside';

type HeldHint = { readonly text: string; readonly beside: Box };

const staysAfterwards = 1_500;
const staysAtMost = 6_000;

const hints = shownOnTop<HeldHint>(() => undefined);
let pressed: unknown;
let timer: ReturnType<typeof setTimeout> | undefined;

function hideAfter(time: number): void {
  clearTimeout(timer);
  timer = setTimeout(() => hints.show(undefined), time);
}

export const useHeldHint = hints.useOnTop;

export function hintFor(text: string): object {
  return {
    onPressIn: ({ currentTarget }: GestureResponderEvent) => {
      pressed = currentTarget;
    },
    onLongPress: () => {
      const beside = boxOf(pressed);
      if (!beside) return;
      hints.show({ text, beside });
      hideAfter(staysAtMost);
    },
    onPressOut: () => {
      pressed = undefined;
      if (hints.shown()?.text === text) hideAfter(staysAfterwards);
    },
  };
}
