import { boxOf } from '../components/measured';
import { focusable, opensAKeyboard } from './use-focus-inside';
import type { Scroller } from './wrong-fields';

export const scrollingBody: Scroller<HTMLElement> = {
  topOfContent: (body) => (boxOf(body)?.top ?? 0) - body.scrollTop,

  scrollTo: (body, top, animated) =>
    body.scrollTo({ top, behavior: animated ? 'smooth' : 'instant' }),

  focusFieldOf: (note, body) => {
    if (!(note instanceof HTMLElement) || !note.id || opensAKeyboard()) return;
    const field = body.querySelector<HTMLElement>(`[aria-describedby="${note.id}"]`);
    const part = field?.matches(focusable) ? field : field?.querySelector<HTMLElement>(focusable);
    part?.focus({ preventScroll: true });
  },
};
