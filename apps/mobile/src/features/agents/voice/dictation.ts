import { showToast, timeToAct } from '@tsynapse/ui';
import { AppState } from 'react-native';

import { addAtCaret } from '@/drafts/caret-store';
import { throwIfAborted } from '@/features/files/on-device/aborted';
import { newId } from '@/features/files/transfers/transfer';

import { useLiveStore, wholeText } from './live-store';
import { followWords, prepareLiveText, type LiveText } from './live-text';
import { engine } from './on-device/engine';
import { RecognitionError } from './on-device/recognition-error';
import type { Microphone, Trouble, VoiceEngine } from './on-device/types';
import {
  keptFor,
  useRecordingStore,
  type Doing,
  type Reason,
  type Recording,
} from './recording-store';
import { takeTurn } from './turns';
import { takesLiveText } from './which-text';

type Running = {
  readonly draft: string;
  readonly microphone: Microphone;
  readonly live: LiveText | undefined;
  readonly end: () => void;
  hurry?: () => void;
};

const everyTick = 100;
const lastWordWithin = 500;
const startsWithin = 2_000;
const deafAfter = 3_000;
const silence = -160;
const quietest = -55;
const loudest = -10;

const levels = new Set<(share: number) => void>();
const removals = new Map<string, ReturnType<typeof setTimeout>>();
const recognitions = new Map<string, AbortController>();
let running: Running | undefined;

const stateOf = () => useRecordingStore.getState();
const nameOf = ({ id }: Recording, part: number) => `${id}-${part}`;
const partsOf = (recording: Recording) =>
  Array.from({ length: recording.parts }, (_, index) => nameOf(recording, index + 1));

export function onLevel(listener: (share: number) => void): () => void {
  levels.add(listener);
  return () => levels.delete(listener);
}

function change(draft: string, fields: Partial<Recording>): void {
  const { byDraft, keep } = stateOf();
  const recording = byDraft[draft];
  if (recording) keep(draft, { ...recording, ...fields });
}

export function drop(draft: string): void {
  const { byDraft, forget } = stateOf();
  const recording = byDraft[draft];
  clearTimeout(removals.get(draft));
  removals.delete(draft);
  if (!recording) return;
  forget(draft);
  useLiveStore.getState().forget(draft);
  for (const name of partsOf(recording)) engine?.remove(name);
}

export function discard(draft: string): void {
  recognitions.get(draft)?.abort();
  void interrupt(draft, 'away');
  drop(draft);
}

export function tidyUp(): void {
  if (!engine) return;
  const { byDraft } = stateOf();
  for (const [draft, { cancelled, changedAt }] of Object.entries(byDraft)) {
    if (cancelled || Date.now() - changedAt > keptFor) drop(draft);
  }
  const known = new Set(Object.values(stateOf().byDraft).flatMap(partsOf));
  for (const name of engine.names()) if (!known.has(name)) engine.remove(name);
}

function whenVisible(): Promise<void> {
  if (AppState.currentState !== 'background') return Promise.resolve();
  return new Promise((resolve) => {
    const subscription = AppState.addEventListener('change', (state) => {
      if (state === 'background') return;
      subscription.remove();
      resolve();
    });
  });
}

function follow(draft: string, microphone: Microphone, earlier: number): () => void {
  let heardAt = 0;
  const timer = setInterval(() => {
    const { millis, loudness } = microphone.hear();
    if (loudness > silence) heardAt = millis;
    const share = Math.min(Math.max((loudness - quietest) / (loudest - quietest), 0), 1);
    for (const listener of levels) listener(share);
    const seconds = Math.floor((earlier + millis) / 1_000);
    const isDeaf = millis - heardAt >= deafAfter;
    const before = stateOf().doing[draft];
    if (before?.name !== 'recording') return;
    if (before.seconds !== seconds || before.isDeaf !== isDeaf) {
      stateOf().tell(draft, { name: 'recording', seconds, isDeaf });
    }
  }, everyTick);
  return () => clearInterval(timer);
}

async function endPart(
  draft: string,
  reason: Reason,
  endLive: keyof LiveText = 'abort',
): Promise<void> {
  const ended = running;
  if (ended?.draft !== draft) return;
  running = undefined;
  const { millis } = ended.microphone.hear();
  ended.end();
  const before = stateOf().byDraft[draft];
  change(draft, { millis: (before?.millis ?? 0) + millis, reason });
  await Promise.all([ended.microphone.stop().catch(() => undefined), ended.live?.[endLive]()]);
}

export async function interrupt(draft: string, reason: Reason): Promise<void> {
  if (stateOf().doing[draft]?.name === 'starting') stateOf().settle(draft);
  if (running?.draft !== draft) return;
  if (running.hurry) {
    running.hurry();
    return;
  }
  stateOf().tell(draft, { name: 'stopping' });
  await endPart(draft, reason);
  stateOf().settle(draft);
}

async function recordPart(
  voice: VoiceEngine,
  draft: string,
  isWanted: () => boolean,
): Promise<void> {
  const before = stateOf().byDraft[draft];
  const id = before?.id ?? newId('voice');
  const parts = (before?.parts ?? 0) + 1;
  const millis = before?.millis ?? 0;
  const name = `${id}-${parts}`;
  const undo = () => {
    if (before) stateOf().keep(draft, before);
    else stateOf().forget(draft);
    voice.remove(name);
  };
  stateOf().keep(draft, { id, parts, millis, reason: 'closed', cancelled: false });
  let microphone: Microphone;
  try {
    microphone = await voice.record(name, () => void interrupt(draft, 'broken'));
  } catch (cause) {
    undo();
    throw cause;
  }
  if (!isWanted() || AppState.currentState === 'background') {
    await microphone.stop().catch(() => undefined);
    undo();
    return;
  }
  voice.keepAwake('recording', true);
  const seconds = Math.floor(millis / 1_000);
  stateOf().tell(draft, { name: 'recording', seconds, isDeaf: false });
  const unfollow = follow(draft, microphone, millis);
  const watch = AppState.addEventListener('change', (state) => {
    if (state === 'background') void interrupt(draft, 'away');
  });
  running = {
    draft,
    microphone,
    live: followWords(voice, draft),
    end: () => {
      unfollow();
      watch.remove();
      voice.keepAwake('recording', false);
    },
  };
}

export async function speak(draft: string): Promise<void> {
  if (!engine || stateOf().doing[draft]) return;
  if (stateOf().byDraft[draft]?.cancelled) drop(draft);
  const { tell, settle, note } = stateOf();
  const start: Doing = { name: 'starting', isNew: !stateOf().byDraft[draft] };
  const isWanted = () => stateOf().doing[draft] === start;
  note(draft, undefined);
  prepareLiveText(draft, !start.isNew);
  tell(draft, start);
  try {
    const readiness = await engine.readiness();
    if (readiness !== 'ready') {
      note(draft, readiness);
      return;
    }
    const answer = await engine.askForMicrophone();
    if (answer !== 'granted') {
      note(draft, answer);
      return;
    }
    const answeredAt = Date.now();
    await whenVisible();
    const isLate = Date.now() - answeredAt > startsWithin;
    if (isWanted() && !isLate) await recordPart(engine, draft, isWanted);
  } catch {
    showToast({
      title: 'The microphone did not start',
      message: 'Another app may be using it. Try again.',
      tone: 'error',
    });
  } finally {
    if (isWanted()) settle(draft);
    if (!stateOf().byDraft[draft]) useLiveStore.getState().forget(draft);
  }
}

async function wordsOf(
  voice: VoiceEngine,
  recording: Recording,
  signal: AbortSignal,
): Promise<string> {
  const said: string[] = [];
  for (const name of partsOf(recording).filter(voice.holdsSound)) {
    throwIfAborted(signal);
    try {
      said.push(await voice.recognize(name, signal));
    } catch (error) {
      if (!(error instanceof RecognitionError) || error.trouble !== 'wordless') throw error;
    }
  }
  if (said.length === 0) throw new RecognitionError('wordless');
  return said.join(' ');
}

function fail(draft: string, trouble: Trouble): void {
  change(draft, { reason: trouble });
  if (trouble === 'no_english') stateOf().note(draft, 'needs_english');
}

export async function turnIntoText(draft: string): Promise<void> {
  const recording = stateOf().byDraft[draft];
  if (!engine || !recording || recognitions.has(draft)) return;
  const voice = engine;
  const stop = new AbortController();
  recognitions.set(draft, stop);
  stateOf().tell(draft, { name: 'recognizing' });
  voice.keepAwake('recognizing', true);
  try {
    const words = await takeTurn(() => wordsOf(voice, recording, stop.signal));
    if (stop.signal.aborted) return;
    addAtCaret(draft, words);
    drop(draft);
  } catch (error) {
    if (stop.signal.aborted) return;
    fail(draft, error instanceof RecognitionError ? error.trouble : 'failed');
  } finally {
    recognitions.delete(draft);
    voice.keepAwake('recognizing', false);
    stateOf().settle(draft);
  }
}

function hearLastWord(last: Running): Promise<'heard' | 'hurried'> {
  return new Promise((resolve) => {
    const timer = setTimeout(() => resolve('heard'), lastWordWithin);
    last.hurry = () => {
      clearTimeout(timer);
      resolve('hurried');
    };
  });
}

export async function finish(draft: string): Promise<void> {
  if (running?.draft !== draft || running.hurry) return;
  stateOf().tell(draft, { name: 'recognizing' });
  const lastWord = await hearLastWord(running);
  await endPart(draft, 'closed', lastWord === 'heard' && takesLiveText() ? 'settle' : 'abort');
  const recording = stateOf().byDraft[draft];
  if (!recording || recording.cancelled) {
    stateOf().settle(draft);
    return;
  }
  if (!partsOf(recording).some((name) => engine?.holdsSound(name))) {
    drop(draft);
    stateOf().settle(draft);
    showToast({ title: 'Nothing was recorded', message: 'Try again.', tone: 'error' });
    return;
  }
  const words = takesLiveText() ? wholeText(draft) : undefined;
  if (words === undefined) {
    await turnIntoText(draft);
    return;
  }
  addAtCaret(draft, words);
  drop(draft);
  stateOf().settle(draft);
}

function takeBack(draft: string, id: string): void {
  if (stateOf().byDraft[draft]?.id !== id) return;
  clearTimeout(removals.get(draft));
  removals.delete(draft);
  change(draft, { cancelled: false, reason: 'taken_back' });
}

export async function cancel(draft: string): Promise<void> {
  const recording = stateOf().byDraft[draft];
  if (!recording) return;
  change(draft, { cancelled: true });
  recognitions.get(draft)?.abort();
  clearTimeout(removals.get(draft));
  removals.set(
    draft,
    setTimeout(() => drop(draft), timeToAct),
  );
  showToast({
    title: 'The recording is deleted',
    action: { label: 'Take back', onPress: () => takeBack(draft, recording.id) },
  });
  await interrupt(draft, 'taken_back');
}

export async function getEnglish(draft: string): Promise<void> {
  if (!engine) return;
  const { note } = stateOf();
  try {
    const result = await engine.getEnglish();
    note(draft, undefined);
    if (result === 'ready') showToast({ title: 'English is on this phone now' });
    else {
      showToast({
        title: 'Android gets English now',
        message: 'Try again in a few minutes.',
      });
    }
  } catch {
    showToast({
      title: 'English did not arrive',
      message: 'The microphone of your keyboard works until then.',
      tone: 'error',
    });
  }
}
