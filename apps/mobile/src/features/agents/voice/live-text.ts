import { hear, settleOpen, useLiveStore } from './live-store';
import type { Listening, VoiceEngine } from './on-device/types';
import { whenNoneWaits } from './turns';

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

export function followWords(voice: VoiceEngine, draft: string): (() => Promise<void>) | undefined {
  if (!stateOf().byDraft[draft] || isResting()) return undefined;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let session: Listening | undefined;
  let hasEnded = false;
  let hasWorked = false;
  let failures = 0;
  const isWanted = () => !hasEnded;

  const again = (works: boolean) => {
    hasWorked ||= works;
    failures = works ? 0 : failures + 1;
    if (!hasWorked && failures >= triesUntilRest) stateOf().change(draft, { comesLater: true });
    timer = setTimeout(() => void listen(), Math.min(firstPause * 2 ** failures, longestPause));
  };

  const listen = async () => {
    await whenNoneWaits();
    if (!isWanted()) return;
    const startedAt = performance.now();
    let results = 0;
    session = voice.listen((words, areSettled) => {
      results += 1;
      hear(draft, words, areSettled);
    });
    await session.ended;
    session = undefined;
    settleOpen(draft);
    if (isWanted()) again(results > 0 || performance.now() - startedAt >= worksAfter);
  };

  void listen();
  return async () => {
    hasEnded = true;
    clearTimeout(timer);
    if (!hasWorked && failures >= triesUntilRest) {
      useLiveStore.setState({ restsUntil: Date.now() + restsFor });
    }
    session?.abort();
    await session?.ended;
  };
}
