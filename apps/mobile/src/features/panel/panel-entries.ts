import type { Clip, PinnedClip } from '@tsynapse/api';

import { factsOf, hiddenText, isKept } from '@/features/clipboard/clip-text';
import type { FromDevice } from '@/features/clipboard/use-device-name';

const longestLine = 200;

export type PanelEntry = {
  readonly id: string;
  readonly text: string;
  readonly line: string;
  readonly facts: string;
  readonly isSensitive: boolean;
  readonly clip?: Clip;
  readonly pin?: PinnedClip;
};

export type PanelLists = {
  readonly pinned: readonly PanelEntry[];
  readonly copied: readonly PanelEntry[];
};

type Listed = {
  readonly pins: readonly PinnedClip[];
  readonly clips: readonly Clip[];
  readonly typed: string;
  readonly now: number;
  readonly nameOf: (from: FromDevice) => string;
};

export const lineOf = (text: string) =>
  text
    .slice(0, 4 * longestLine)
    .trim()
    .replace(/\s+/g, ' ')
    .slice(0, longestLine);

function finder(typed: string): (text: string) => boolean {
  const words = typed.toLowerCase().split(/\s+/).filter(Boolean);
  return (text) => {
    const searched = text.toLowerCase();
    return words.every((word) => searched.includes(word));
  };
}

export function listsOf({ pins, clips, typed, now, nameOf }: Listed): PanelLists {
  const matches = finder(typed);
  const pinnedTexts = new Set(pins.map(({ text }) => text));
  const isListed = (clip: Clip) =>
    isKept(clip, now) &&
    (clip.sensitive ? typed.trim() === '' : !pinnedTexts.has(clip.text) && matches(clip.text));
  return {
    pinned: pins
      .filter(({ text }) => matches(text))
      .map((pin) => ({
        id: pin.id,
        text: pin.text,
        line: lineOf(pin.text),
        facts: nameOf(pin),
        isSensitive: false,
        pin,
      })),
    copied: clips.filter(isListed).map((clip) => ({
      id: clip.id,
      text: clip.text,
      line: clip.sensitive ? hiddenText : lineOf(clip.text),
      facts: factsOf(clip, nameOf(clip), now),
      isSensitive: clip.sensitive ?? false,
      clip,
    })),
  };
}
