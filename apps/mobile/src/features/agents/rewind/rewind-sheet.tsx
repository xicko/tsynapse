import { t } from '@lingui/core/macro';
import type { AgentEvent, AgentRewind, AgentSession } from '@tsynapse/api';
import { BottomSheet, EmptyState, showToast, Text } from '@tsynapse/ui';
import { Radio, RadioGroup } from '@tsynapse/ui/choices/radio';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { NeedsUpdate } from '@/components/needs-update';
import { Notice } from '@/components/notice';
import { useStillShown } from '@/components/use-still-shown';
import { WakeOffer } from '@/features/files/wake-offer';
import { problemOf } from '@/hub/failure';
import { showFailure } from '@/hub/show-failure';
import { QueryView } from '@/queries/query-view';

import { attachedFrom } from '../attachments/attachment';
import { whoIsOlder } from '../changes/change-queries';
import { useComposerDraft } from '../queue/use-composer-draft';
import { useSession } from '../sessions/session-queries';
import { ChangedFiles, WhatStays } from '../take-back/what-changes';
import { useComputers } from '../use-computers';

import { useRewind, useRewindLook } from './rewind-queries';
import { whyFilesStay, whyNotBack } from './rewind-words';

const sheetId = 'rewind-sheet';

type RewindRequest = { readonly sessionId: string; readonly message: AgentEvent };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'rewind-sheet': SheetDefinition<{ payload: RewindRequest }>;
  }
}

type Reach = 'conversation' | 'files';

function tellOfFiles({ files }: AgentRewind) {
  if (!files || files.takenBack || files.obstacle === 'nothing') return;
  const message = whyFilesStay(files);
  showToast({
    title: t`Rewound, but the files stay`,
    tone: 'warning',
    ...(message ? { message } : {}),
  });
}

type LookProps = RewindRequest & { readonly look: AgentRewind };

function Look({ sessionId, message, look }: LookProps) {
  const [reach, setReach] = useState<Reach>('conversation');
  const open = useStillShown();
  const returnText = useComposerDraft(sessionId);
  const { mutateOnce, isPending, data, error } = useRewind({
    sessionId,
    sequence: message.sequence,
  });
  const { obstacle, files } = look;
  const stay = whyFilesStay(files);
  const withFiles = reach === 'files' && !stay;
  const isChanged = data?.rewound === false && !obstacle;

  const rewind = () => {
    void mutateOnce(withFiles ? files?.state : undefined)?.then(
      async (answer) => {
        if (!answer.rewound) return;
        returnText(message.text ?? '', attachedFrom(message.attachments ?? []));
        if (open.current) await SheetManager.hide(sheetId);
        if (withFiles) tellOfFiles(answer);
      },
      (failure: unknown) => {
        if (!open.current) showFailure(t`The session was not rewound`, failure);
      },
    );
  };

  return (
    <>
      {obstacle ? (
        <EmptyState {...whyNotBack(obstacle)} />
      ) : (
        <>
          <Text fontSize="$3" color="$textMuted">
            {t`The agent forgets this message and everything after it. Its text returns to the message field.`}
          </Text>
          <RadioGroup label={t`What goes back`} selected={reach} onSelect={setReach}>
            <YStack>
              <Radio
                value="conversation"
                label={t`Only the conversation`}
                explanation={t`The files stay as they are now.`}
              />
              <Radio
                value="files"
                label={t`The conversation and the files`}
                explanation={stay ?? t`Only what the agent changed since then. Commits stay.`}
                disabled={stay !== undefined}
              />
            </YStack>
          </RadioGroup>
          {withFiles && files ? (
            <>
              <ChangedFiles look={files} />
              <WhatStays look={files} />
            </>
          ) : null}
        </>
      )}
      <FormButtons
        submitLabel={t`Rewind`}
        icon="takeBack"
        busy={isPending}
        disabled={obstacle !== undefined}
        problem={
          isChanged
            ? t`The files have changed since you opened this. Look again.`
            : problemOf(error)
        }
        onCancel={() => void SheetManager.hide(sheetId)}
        onSubmit={rewind}
      />
    </>
  );
}

type RewindBodyProps = { readonly session: AgentSession; readonly message: AgentEvent };

function RewindBody({ session, message }: RewindBodyProps) {
  const computers = useComputers();
  const computer = computers.get(session.nodeId);
  const name = computers.nameOf(session.nodeId);
  const isAway = computer?.connected === false;
  const query = useRewindLook({ sessionId: session.id, sequence: message.sequence }, !isAway);
  if (isAway) {
    return (
      <>
        <Notice
          title={t`${name} is not connected`}
          message={t`The session can be rewound when the computer is back.`}
        />
        <WakeOffer computer={computer} inGap="$4" then={t`Then the session can be rewound.`} />
      </>
    );
  }
  const older = query.data ? undefined : whoIsOlder(query.error);
  if (older) return <NeedsUpdate computer={older === 'computer' ? name : undefined} />;
  return (
    <QueryView
      query={query}
      fits="content"
      loading={t`Looking for the message…`}
      failed={t`Could not ask ${name}`}
    >
      {(look) => <Look sessionId={session.id} message={message} look={look} />}
    </QueryView>
  );
}

function OpenedRewind({ sessionId, message }: RewindRequest) {
  const { data: session } = useSession(sessionId);
  return (
    <BottomSheet
      id={sheetId}
      title={t`Rewind to here`}
      subtitle={t`What was said since then stays readable.`}
    >
      {session ? <RewindBody session={session} message={message} /> : null}
    </BottomSheet>
  );
}

export function RewindSheet({ payload }: SheetProps<'rewind-sheet'>) {
  return payload ? <OpenedRewind {...payload} /> : null;
}
