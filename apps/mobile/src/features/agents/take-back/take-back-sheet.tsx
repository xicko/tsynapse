import { t } from '@lingui/core/macro';
import type { AgentTakeBack } from '@tsynapse/api';

import { BottomSheet, EmptyState, showToast } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';

import { FormButtons } from '@/components/form-buttons';
import { NeedsUpdate } from '@/components/needs-update';
import { useStillShown } from '@/components/use-still-shown';
import { problemOf } from '@/hub/failure';
import { showFailure } from '@/hub/show-failure';
import { QueryView } from '@/queries/query-view';
import { openSheet } from '@/sheets/open-sheet';

import { whoIsOlder } from '../changes/change-queries';

import { useTakeBackLook, useTakeTurnBack } from './take-back-queries';
import { whyItStays, wordsFor, type NextStep } from './take-back-text';
import { ChangedFiles, WhatStays } from './what-changes';

const sheetId = 'take-back-sheet';

type TakeBackRequest = {
  readonly sessionId: string;
  readonly computer: string;
  readonly step: NextStep;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'take-back-sheet': SheetDefinition<{ payload: TakeBackRequest }>;
  }
}

export function openTakeBack(request: TakeBackRequest) {
  void openSheet(sheetId, request);
}

type LookProps = TakeBackRequest & { readonly look: AgentTakeBack };

function Look({ sessionId, step, look }: LookProps) {
  const open = useStillShown();
  const { mutateOnce, isPending, data, error } = useTakeTurnBack(sessionId, step.whole === true);
  const words = wordsFor(step);
  const { obstacle, state, turn } = look;
  const isAnother = !obstacle && turn !== step.turn;
  const isChanged = data?.takenBack === false && !obstacle;

  const close = async () => {
    if (open.current) await SheetManager.hide(sheetId);
  };

  const takeBack = () => {
    if (!state) return;
    void mutateOnce(state)?.then(
      ({ takenBack }) => {
        if (takenBack) void close().then(() => showToast({ title: words.done }));
      },
      (failure: unknown) => {
        const { title } = words;
        if (!open.current) showFailure(t`${title} did not work`, failure);
      },
    );
  };

  return (
    <>
      {obstacle ? <EmptyState {...whyItStays(obstacle)} /> : null}
      {isAnother ? (
        <EmptyState
          title={t`Another turn has ended`}
          message={t`Close this and look at it first.`}
        />
      ) : (
        <ChangedFiles look={look} />
      )}
      <WhatStays look={look} />
      <FormButtons
        submitLabel={words.submit}
        icon="takeBack"
        busy={isPending}
        disabled={obstacle !== undefined || isAnother}
        problem={
          isChanged
            ? t`The files have changed since you opened this. Look again.`
            : problemOf(error)
        }
        onCancel={() => void SheetManager.hide(sheetId)}
        onSubmit={takeBack}
      />
    </>
  );
}

function TakeBackBody(request: TakeBackRequest) {
  const query = useTakeBackLook(request.sessionId, request.step.whole === true);
  const older = query.data ? undefined : whoIsOlder(query.error);
  if (older) return <NeedsUpdate computer={older === 'computer' ? request.computer : undefined} />;
  return (
    <QueryView
      query={query}
      fits="content"
      loading={t`Comparing the folder…`}
      failed={t`Could not compare the folder`}
    >
      {(look) => <Look {...request} look={look} />}
    </QueryView>
  );
}

export function TakeBackSheet({ payload }: SheetProps<'take-back-sheet'>) {
  const words = payload && wordsFor(payload.step);
  return (
    <BottomSheet id={sheetId} title={words?.title ?? ''} subtitle={words?.wayBack}>
      {payload ? <TakeBackBody {...payload} /> : null}
    </BottomSheet>
  );
}
