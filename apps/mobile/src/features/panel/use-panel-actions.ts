import { t } from '@lingui/core/macro';
import { useRef, useState } from 'react';

import type { DesktopShell } from '@/desktop/desktop-shell';
import { useDeleteClip, useDeleteClips } from '@/features/clipboard/clip-queries';
import { loadPicture } from '@/features/clipboard/load-picture';
import { isPinExplained, notePinExplained, pinNote } from '@/features/clipboard/pin-note';
import { usePin, useUnpin } from '@/features/clipboard/pin-queries';
import { useDesktopAction } from '@/features/settings/use-desktop-action';
import { useHub } from '@/hub/hub-session';

import { canBePinned, type PanelEntry } from './panel-entries';
import type { Question } from './panel-question';

const secondsUntil = (time: string) =>
  Math.max(1, Math.round((Date.parse(time) - Date.now()) / 1000));

export function usePanelActions(shell: DesktopShell) {
  const [question, setQuestion] = useState<Question>();
  const { api } = useHub();
  const [loadingId, setLoadingId] = useState<string>();
  const loading = useRef<AbortController>(undefined);
  const { run } = useDesktopAction(t`That did not work`);
  const { mutate: pinClip } = usePin();
  const unpin = useUnpin();
  const deleteClip = useDeleteClip();
  const { mutate: deleteAll } = useDeleteClips();

  const takePicture = async (id: string) => {
    const { signal } = (loading.current = new AbortController());
    setLoadingId(id);
    try {
      const picture = await loadPicture(api, id, signal);
      if (!signal.aborted) await shell.takePicture(picture);
    } catch (error) {
      if (!signal.aborted) throw error;
    } finally {
      setLoadingId(undefined);
    }
  };
  const stopLoading = () => loading.current?.abort();

  const take = ({ id, text, clip }: PanelEntry) =>
    run(() =>
      clip?.picture
        ? takePicture(id)
        : shell.takeText({
            text,
            secondsLeft: clip?.sensitive ? secondsUntil(clip.expiresAt) : null,
          }),
    );

  const pin = (entry: PanelEntry) => {
    const { pin: pinned, clip } = entry;
    if (pinned) unpin(pinned.id);
    else if (clip && canBePinned(entry)) {
      if (isPinExplained()) pinClip(clip);
      else {
        setQuestion({
          text: pinNote,
          yes: t`Pin it`,
          because: 'access',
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
      text: t`Delete everything that is not pinned, on all your devices?`,
      yes: t`Delete`,
      because: 'lost',
      run: () => deleteAll(),
    });

  const answer = (agreed: boolean) => {
    setQuestion(undefined);
    if (agreed) question?.run();
  };

  return { question, answer, take, loadingId, stopLoading, pin, remove, clear };
}
