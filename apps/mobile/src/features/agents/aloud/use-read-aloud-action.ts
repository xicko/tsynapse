import { t } from '@lingui/core/macro';
import { Volume2 } from '@tamagui/lucide-icons';
import { pictures } from '@tsynapse/ui';
import type { QuietAction } from '@tsynapse/ui/content/quiet-actions';
import { useFocusEffect } from 'expo-router';
import { useCallback, useSyncExternalStore } from 'react';

import { useRecordingStore } from '../voice/recording-store';

import { engine } from './engine/engine';
import {
  nameOf,
  readAloud,
  stopReading,
  stopReadingOf,
  useReadingStore,
  type Answer,
} from './reading';

const withoutVoices = () => () => undefined;
const hasVoice = () => engine?.hasVoice() ?? false;

const useHasVoice = () => useSyncExternalStore(engine?.onVoices ?? withoutVoices, hasVoice);

export function useStopReadingOnLeaving(sessionId: string): void {
  useFocusEffect(useCallback(() => () => stopReadingOf(sessionId), [sessionId]));
}

export function useReadAloudAction(
  answer: Answer | undefined,
  text: string | undefined,
): readonly QuietAction[] {
  const name = answer && nameOf(answer);
  const isRead = useReadingStore(({ reading }) => reading !== undefined && reading.name === name);
  const isListening = useRecordingStore(({ doing }) =>
    Object.values(doing).some(({ name: act }) => act === 'starting' || act === 'recording'),
  );
  const canRead = useHasVoice();
  if (!answer || text === undefined || !canRead) return [];
  const [start, stop] = [t`Read aloud`, t`Stop`];
  const shared = { name: 'read-aloud', others: [start, stop] };
  return [
    isRead
      ? {
          ...shared,
          words: stop,
          label: t`Stop reading aloud`,
          icon: pictures.stop,
          run: stopReading,
        }
      : {
          ...shared,
          words: start,
          icon: Volume2,
          disabled: isListening,
          run: () => void readAloud(answer, text),
        },
  ];
}
