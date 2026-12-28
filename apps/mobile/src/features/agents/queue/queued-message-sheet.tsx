import { t } from '@lingui/core/macro';
import { ApiError, type AgentSession, type WaitingMessage } from '@tsynapse/api';

import { BottomSheet, scale } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { useDraft } from '@/drafts/use-draft';
import { useHub } from '@/hub/hub-session';
import { triedAgainLater } from '@/hub/let-pass';
import { openSheet } from '@/sheets/open-sheet';

import { AttachButton } from '../attachments/attach-button';
import { AttachedStrip } from '../attachments/attached-strip';
import { attachedFrom } from '../attachments/attachment';
import { useAttachments } from '../attachments/use-attachments';
import { MultilineField } from '../multiline-field';
import { useWaitingMessages } from '../sessions/waiting-queries';

import { editMessage, useEditMessage } from './queue-queries';
import { useComposerDraft } from './use-composer-draft';

const sheetId = 'queued-message-sheet';
const messageLimit = 100_000;
const holdAgainAfter = 60_000;

type QueuedMessageRequest = { readonly session: AgentSession; readonly message: WaitingMessage };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'queued-message-sheet': SheetDefinition<{ payload: QueuedMessageRequest }>;
  }
}

export function openQueuedMessage(session: AgentSession, message: WaitingMessage) {
  void openSheet(sheetId, { session, message });
}

function useHold({ session, message }: QueuedMessageRequest) {
  const { api } = useHub();
  const isSaved = useRef(false);
  const { id, revision = 1 } = message;
  const hold = useEffectEvent((editing: boolean) => {
    editMessage(api, session.id, id, { revision, editing }).catch(triedAgainLater);
  });
  const release = useEffectEvent(() => {
    if (!isSaved.current) hold(false);
  });
  useEffect(() => {
    hold(true);
    const timer = setInterval(() => hold(true), holdAgainAfter);
    return () => {
      clearInterval(timer);
      release();
    };
  }, []);
  return isSaved;
}

function QueuedMessageForm({ session, message }: QueuedMessageRequest) {
  const name = `queued/${message.id}`;
  const initial = attachedFrom(message.attachments ?? []);
  const { text, setText } = useDraft(name, message.text);
  const attachments = useAttachments(name, initial);
  const toComposer = useComposerDraft(session.id);
  const { data } = useWaitingMessages(session.id);
  const live = data?.items.find(({ id }) => id === message.id);
  const [replaces, setReplaces] = useState(false);
  const revision = (replaces ? live?.revision : message.revision) ?? 1;
  const edit = useEditMessage(session.id, message.id);
  const isSaved = useHold({ session, message });
  const form = useSheetForm({ sheetId, fields: ['text'], failed: t`Could not change the message` });

  const forget = () => {
    setText(message.text);
    attachments.reset();
  };

  const keepInComposer = () => {
    toComposer(
      text,
      attachments.shown.map(({ progress: _, ...item }) => item),
    );
    return {
      title: t`It is no longer in the queue`,
      message: t`What you changed is in the message field.`,
    };
  };

  const problemOf = () => {
    if (text.trim() === '' && attachments.isEmpty) return t`Write a text or add a picture.`;
    return attachments.isUploaded ? undefined : t`Not every picture or file is uploaded yet.`;
  };

  const change = async () => {
    try {
      await edit.mutateAsync({ revision, text, attachments: attachments.ids });
    } catch (error) {
      if (!(error instanceof ApiError)) throw error;
      if (error.status === 409 && live?.afterTurn) {
        setReplaces(true);
        const detail = t`This message was changed on another device. Save again to replace that text.`;
        throw new ApiError(409, { type: 'about:blank', detail });
      }
      if (error.status !== 404) throw error;
      return keepInComposer();
    }
    return undefined;
  };

  const save = () => {
    const problem = problemOf();
    if (problem) {
      form.report({ text: problem });
      return;
    }
    void form.save(async () => {
      const told = await change();
      isSaved.current = true;
      forget();
      return told;
    });
  };

  return (
    <>
      <MultilineField
        isDraft
        label={t`Message`}
        value={text}
        onChangeText={(typed) => {
          form.forget('text');
          setText(typed);
        }}
        onSubmit={save}
        error={form.problems.text}
        maxLength={messageLimit}
        minH={scale.size[12]}
        mostLines={10}
      />
      <YStack gap="$4" pointerEvents={form.busy ? 'none' : 'auto'}>
        <AttachedStrip
          shown={attachments.shown}
          onRemove={attachments.remove}
          onTryAgain={attachments.tryAgain}
        />
        <XStack>
          <AttachButton count={attachments.shown.length} onPicked={attachments.add} />
        </XStack>
      </YStack>
      <FormButtons
        submitLabel={t`Save`}
        icon="agree"
        busy={form.busy}
        problem={form.formProblem}
        onCancel={() => {
          forget();
          form.cancel();
        }}
        onSubmit={save}
      />
    </>
  );
}

export function QueuedMessageSheet({ payload }: SheetProps<'queued-message-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Change a queued message`}>
      {payload ? <QueuedMessageForm {...payload} /> : null}
    </BottomSheet>
  );
}
