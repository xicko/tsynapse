import { t } from '@lingui/core/macro';
import type { ScreenQuality } from '@tsynapse/api';
import { shallow } from 'zustand/shallow';

export type Quality = ScreenQuality;

const standard: Quality = { longestSide: 1280, bitRate: 3_000_000, framesPerSecond: 60 };

export const levels: readonly Quality[] = [
  { longestSide: 640, bitRate: 400_000, framesPerSecond: 15 },
  { longestSide: 800, bitRate: 800_000, framesPerSecond: 24 },
  { longestSide: 1024, bitRate: 1_500_000, framesPerSecond: 30 },
  standard,
  { longestSide: 1600, bitRate: 6_000_000, framesPerSecond: 60 },
  { longestSide: 1920, bitRate: 10_000_000, framesPerSecond: 60 },
];

export const choices = [
  { value: 'automatic', label: t`Automatic` },
  { value: 'high', label: t`High, up to 0.8 MB a second`, level: 4 },
  { value: 'medium', label: t`Medium, up to 0.4 MB a second`, level: 3 },
  { value: 'low', label: t`Low, up to 0.1 MB a second`, level: 1 },
] as const;

export type QualityChoice = (typeof choices)[number]['value'];

export const choiceNamed = (name: unknown): QualityChoice =>
  choices.find(({ value }) => value === name)?.value ?? 'automatic';

const levelsAtOnce = 2;
const longLag = 250;
const lagOfAFault = 1_000;
const fewestPictures = 5;
const troubledPeriods = 2;
const firstPatience = 12_000;
const longestPatience = 300_000;
const proofTime = 20_000;
const safeShare = 0.8;
const bitsInByte = 8;
const sharpEnough = 0.9;

const middleOf = (sorted: readonly number[]) => sorted[Math.floor(sorted.length / 2)] ?? 0;

function withSide(steps: readonly Quality[], level: number, largestSide: number): Quality {
  const wanted = steps[level] ?? standard;
  const small = steps.find(({ longestSide }) => longestSide >= largestSide);
  if (!small || small.longestSide >= wanted.longestSide) return wanted;
  const { longestSide, bitRate, framesPerSecond } = small;
  const enough = (bitRate * wanted.framesPerSecond) / framesPerSecond;
  return { ...wanted, longestSide, bitRate: Math.min(wanted.bitRate, enough) };
}

const levelFor = (choice: QualityChoice) => {
  const chosen = choices.find(({ value }) => value === choice);
  return chosen && 'level' in chosen ? chosen.level : undefined;
};

export type Ladder = { readonly levels: readonly Quality[]; readonly first: number };

const ofPhones: Ladder = { levels, first: 3 };

export function createPace(now: () => number = Date.now, { levels: steps, first } = ofPhones) {
  let choice: QualityChoice = 'automatic';
  let level = first;
  let largestSide = Infinity;
  let baseline = Infinity;
  let lags: number[] = [];
  let bytes = 0;
  let pictures = 0;
  let measuredFrom = now();
  let troubles = 0;
  let calmSince = now();
  let raisedAt = -Infinity;
  let patience = firstPatience;

  const current = (): Quality => {
    const chosen = levelFor(choice);
    return withSide(steps, chosen ?? level, chosen === undefined ? largestSide : Infinity);
  };

  function startPeriod() {
    lags = [];
    bytes = 0;
    pictures = 0;
    measuredFrom = now();
  }

  function forget() {
    baseline = Infinity;
    troubles = 0;
    startPeriod();
  }

  function lower(bytesPerSecond: number | undefined) {
    let next = Math.max(0, level - 1);
    const affordable = (bytesPerSecond ?? Infinity) * bitsInByte * safeShare;
    while (next > 0 && (steps[next]?.bitRate ?? 0) > affordable) next -= 1;
    if (now() - raisedAt < proofTime) patience = Math.min(longestPatience, patience * 2);
    level = next;
    calmSince = now();
    forget();
  }

  function raise() {
    if (level >= steps.length - 1 || now() - calmSince < patience) return;
    if (shallow(withSide(steps, level + 1, largestSide), current())) return;
    level += 1;
    raisedAt = now();
    calmSince = now();
    forget();
  }

  return {
    current,
    getChoice: () => choice,
    choose: (next: QualityChoice) => {
      choice = next;
      calmSince = now();
      forget();
    },
    fit: (pixels: number) => {
      const enough = steps.find(({ longestSide }) => longestSide >= pixels * sharpEnough);
      largestSide = enough?.longestSide ?? Infinity;
    },
    restart: forget,
    missFirst: () => {
      level = Math.max(0, level - levelsAtOnce);
      calmSince = now();
    },
    arrive: (time: number, size: number) => {
      const delay = now() - time;
      baseline = Math.min(baseline, delay);
      lags.push(delay - baseline);
      bytes += size;
      pictures += 1;
    },
    fault: () => {
      lags.push(...Array.from({ length: fewestPictures }, () => lagOfAFault));
      troubles = troubledPeriods - 1;
    },
    review: (): Quality => {
      const lasted = now() - measuredFrom;
      const isKnown = lags.length >= fewestPictures;
      const isLate = isKnown && middleOf([...lags].sort((a, b) => a - b)) > longLag;
      const isMeasured = pictures >= fewestPictures && lasted > 0;
      const bytesPerSecond = isMeasured ? (bytes * 1000) / lasted : undefined;
      startPeriod();
      if (isLate) {
        troubles += 1;
        calmSince = now();
        if (troubles >= troubledPeriods) lower(bytesPerSecond);
      } else if (isKnown) {
        troubles = 0;
        raise();
      }
      return current();
    },
  };
}
