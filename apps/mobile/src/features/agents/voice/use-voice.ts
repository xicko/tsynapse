import { useFocusEffect } from 'expo-router';
import { useCallback } from 'react';

import { useHub } from '@/hub/hub-session';

import { cancel, finish, getEnglish, interrupt, speak, turnIntoText } from './dictation';
import { engine } from './on-device/engine';
import { useRecordingStore, type Recording } from './recording-store';

export const offersVoice = engine !== undefined;

export type Voice = ReturnType<typeof useVoice>;

const isShown = (recording: Recording | undefined) => recording && !recording.cancelled;

export function useVoice(draftName: string) {
  const { hubUrl } = useHub();
  const draft = `${hubUrl}/${draftName}`;
  const recording = useRecordingStore(({ byDraft }) => byDraft[draft]);
  const doing = useRecordingStore((state) => state.doing[draft]);
  const note = useRecordingStore(({ notes }) => notes[draft]);
  useFocusEffect(useCallback(() => () => void interrupt(draft, 'away'), [draft]));
  return {
    draft,
    recording: isShown(recording) ? recording : undefined,
    doing,
    note,
    speak: () => void speak(draft),
    finish: () => void finish(draft),
    cancel: () => void cancel(draft),
    turnIntoText: () => void turnIntoText(draft),
    getEnglish: () => getEnglish(draft),
    closeNote: () => useRecordingStore.getState().note(draft, undefined),
  };
}
