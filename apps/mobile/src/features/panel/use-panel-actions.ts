import { useState } from 'react';

import type { DesktopShell } from '@/desktop/desktop-shell';
import { useDeleteClip, useDeleteClips } from '@/features/clipboard/clip-queries';
import { isPinExplained, notePinExplained, pinNote } from '@/features/clipboard/pin-note';
import { usePin, useUnpin } from '@/features/clipboard/pin-queries';
import { useDesktopAction } from '@/features/settings/use-desktop-action';

import type { PanelEntry } from './panel-entries';
import type { Question } from './panel-question';

const secondsUntil = (time: string) =>
  Math.max(1, Math.round((Date.parse(time) - Date.now()) / 1000));

export function usePanelActions(shell: DesktopShell) {
  const [question, setQuestion] = useState<Question>();
  const { run } = useDesktopAction('That did not work');
  const { mutate: pinClip } = usePin();
  const { mutate: unpin } = useUnpin();
  const { mutate: deleteClip } = useDeleteClip();
  const { mutate: deleteAll } = useDeleteClips();

  const take = ({ text, clip }: PanelEntry) =>
    run(() =>
      shell.takeText({
        text,
        secondsLeft: clip?.sensitive ? secondsUntil(clip.expiresAt) : null,
      }),
    );

  const pin = ({ pin: pinned, clip }: PanelEntry) => {
    if (pinned) unpin(pinned.id);
    else if (clip && !clip.sensitive) {
      if (isPinExplained()) pinClip(clip);
      else {
        setQuestion({
          text: pinNote,
          yes: 'Pin it',
          run: () => {
            notePinExplained();
            pinClip(clip);
          },
        });
      }
    }
  };

  const remove = ({ pin: pinned, clip }: PanelEntry) => {
    if (pinned) unpin(pinned.id);
    else if (clip) deleteClip(clip.id);
  };

  const clear = () =>
    setQuestion({
      text: 'Delete everything that is not pinned, on all your devices?',
      yes: 'Delete',
      run: () => deleteAll(),
    });

  const answer = (agreed: boolean) => {
    setQuestion(undefined);
    if (agreed) question?.run();
  };

  return { question, answer, take, pin, remove, clear };
}
