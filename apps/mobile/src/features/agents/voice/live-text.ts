import { hear, settleOpen, useLiveStore } from './live-store';
import type { Listening, VoiceEngine } from './on-device/types';
import { whenNoneWaits } from './turns';

export type LiveText = Record<'settle' | 'abort', () => Promise<void>>;

const startsWithin = 1_000;
const firstPause = 500;
const longestPause = 30_000;
const worksAfter = 5_000;
const triesUntilRest = 4;
const restsFor = 10 * 60 * 1_000;

const stateOf = () => useLiveStore.getState();
const isResting = () => Date.now() < stateOf().restsUntil;

export function prepareLiveText(draft: string, hasEarlier: boolean): void {
  if (!isResting()) stateOf().begin(draft, hasEarlier);
}

export function followWords(voice: VoiceEngine, draft: string): LiveText | undefined {
  const before = stateOf().byDraft[draft];
  if (!before || isResting()) return undefined;
  const askedAt = performance.now();
  let timer: ReturnType<typeof setTimeout> | undefined;
  let session: Listening | undefined;
  let hasEnded = false;
  let hasGap = !before.isWhole;
  let hasWorked = false;
  let failures = 0;
  const isWanted = () => !hasEnded;
  stateOf().change(draft, { isWhole: false });

  const again = (works: boolean) => {
    hasGap = true;
    hasWorked ||= works;
    failures = works ? 0 : failures + 1;
    if (!hasWorked && failures >= triesUntilRest) stateOf().change(draft, { comesLater: true });
    timer = setTimeout(() => void listen(), Math.min(firstPause * 2 ** failures, longestPause));
  };

  const listen = async () => {
    await whenNoneWaits();
    if (!isWanted()) return;
    const startedAt = performance.now();
    hasGap ||= startedAt - askedAt > startsWithin;
    let results = 0;
    session = voice.listen((words, areSettled) => {
      results += 1;
      hear(draft, words, areSettled);
    });
    const end = await session.ended;
    session = undefined;
    settleOpen(draft);
    if (isWanted()) again(results > 0 || performance.now() - startedAt >= worksAfter);
    else stateOf().change(draft, { isWhole: end === 'settled' && !hasGap });
  };

  const end = async (how: 'settle' | 'abort') => {
    hasEnded = true;
    clearTimeout(timer);
    if (!hasWorked && failures >= triesUntilRest) {
      useLiveStore.setState({ restsUntil: Date.now() + restsFor });
    }
    session?.[how]();
    await session?.ended;
  };

  void listen();
  return { settle: () => end('settle'), abort: () => end('abort') };
}
