import {
  createContext,
  use,
  useCallback,
  useLayoutEffect,
  useMemo,
  useRef,
  type RefObject,
} from 'react';
import { useReducedMotion } from 'react-native-reanimated';

import { boxOf } from '../components/measured';
import type { Box } from '../components/place-beside';
import { motion } from '../theme/motion';

type Note = { readonly current: unknown };

type WrongFields = {
  readonly add: (note: Note) => () => void;
  readonly showFirst: () => () => void;
};

export type Scroller<View> = {
  readonly topOfContent: (view: View) => number | undefined;
  readonly scrollTo: (view: View, top: number, animated: boolean) => void;
  readonly focusFieldOf?: (note: unknown, view: View) => void;
};

type Places<View> = {
  readonly view: RefObject<View | null>;
  readonly buttons?: Note;
  readonly scroller: Scroller<View>;
};

const notesHaveUnfolded = motion.relaxed;

export const WrongFieldsInside = createContext<WrongFields | undefined>(undefined);

function topmostOf(notes: ReadonlySet<Note>) {
  const placed = Array.from(notes).flatMap(({ current }) => {
    const box = boxOf(current);
    return box ? [{ note: current, box }] : [];
  });
  return placed.sort((one, other) => one.box.top - other.box.top)[0];
}

function wayToMiddle(box: Box, view: Box, buttons: Box | undefined): number | undefined {
  const end = Math.min(view.top + view.height, buttons?.top ?? Infinity);
  if (box.top >= view.top && box.top + box.height <= end) return undefined;
  return (end - view.top - box.height) / 2;
}

function bringTopmostIntoView<View>(
  notes: ReadonlySet<Note>,
  { view: { current: view }, buttons, scroller }: Places<View>,
  isCalm: boolean,
) {
  const topmost = topmostOf(notes);
  const around = boxOf(view);
  const start = view ? scroller.topOfContent(view) : undefined;
  if (!view || !topmost || !around || start === undefined) return undefined;
  const above = wayToMiddle(topmost.box, around, boxOf(buttons?.current));
  if (above !== undefined) {
    scroller.scrollTo(view, Math.max(0, topmost.box.top - start - above), !isCalm);
  }
  return { note: topmost.note, view };
}

export function useWrongFields<View>({ view, buttons, scroller }: Places<View>): WrongFields {
  const isCalm = useReducedMotion();
  const notes = useRef<ReadonlySet<Note>>(new Set());

  const add = useCallback((note: Note) => {
    notes.current = new Set([...notes.current, note]);
    return () => {
      notes.current = new Set([...notes.current].filter((other) => other !== note));
    };
  }, []);

  const showFirst = useCallback(() => {
    const places = { view, scroller, ...(buttons ? { buttons } : {}) };
    const show = () => bringTopmostIntoView(notes.current, places, isCalm);
    const shown = show();
    if (shown) scroller.focusFieldOf?.(shown.note, shown.view);
    const timer = setTimeout(show, notesHaveUnfolded);
    return () => clearTimeout(timer);
  }, [view, buttons, scroller, isCalm]);

  return useMemo(() => ({ add, showFirst }), [add, showFirst]);
}

export function useNoteOfField<Element>(isWrong: boolean): RefObject<Element | null> {
  const fields = use(WrongFieldsInside);
  const note = useRef<Element>(null);
  useLayoutEffect(() => (isWrong ? fields?.add(note) : undefined), [isWrong, fields]);
  return note;
}

export const useShowFirstWrong = () => use(WrongFieldsInside)?.showFirst;
