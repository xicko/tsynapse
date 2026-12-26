import { useFocusEffect } from 'expo-router';
import { useCallback } from 'react';

import { keepInitial } from '@/drafts/use-draft';
import { useHub } from '@/hub/hub-session';

import { cancel, finish, getEnglish, interrupt, speak, turnIntoText } from './dictation';
import { engine } from './on-device/engine';
import { useRecordingStore, type Recording } from './recording-store';

export const offersVoice = engine !== undefined;

export type Voice = ReturnType<typeof useVoice>;

const shown = (recording: Recording | undefined) =>
  recording?.cancelled === false ? recording : undefined;

export function useHasRecording(draftName: string): boolean {
  const { hubUrl } = useHub();
  return useRecordingStore(({ byDraft }) => shown(byDraft[`${hubUrl}/${draftName}`]) !== undefined);
}

export function useVoice(draftName: string, initial = '') {
  const { hubUrl } = useHub();
  const draft = `${hubUrl}/${draftName}`;
  const recording = useRecordingStore(({ byDraft }) => byDraft[draft]);
  const doing = useRecordingStore((state) => state.doing[draft]);
  const note = useRecordingStore(({ notes }) => notes[draft]);
  useFocusEffect(useCallback(() => () => void interrupt(draft, 'away'), [draft]));
  return {
    draft,
    recording: shown(recording),
    doing,
    note,
    speak: () => {
      keepInitial(draft, initial);
      void speak(draft);
    },
    finish: () => void finish(draft),
    cancel: () => void cancel(draft),
    turnIntoText: () => void turnIntoText(draft),
    getEnglish: () => getEnglish(draft),
    closeNote: () => useRecordingStore.getState().note(draft, undefined),
  };
}
