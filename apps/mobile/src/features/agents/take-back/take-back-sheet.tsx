import { plural, t } from '@lingui/core/macro';
import type { AgentTakeBack } from '@tsynapse/api';

import { BottomSheet, EmptyState, oneLineOrTwo, showToast, Text } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { XStack, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { NeedsUpdate } from '@/components/needs-update';
import { revealHidden } from '@/components/plain-text';
import { useStillShown } from '@/components/use-still-shown';
import { problemOf } from '@/hub/failure';
import { showFailure } from '@/hub/show-failure';
import { QueryView } from '@/queries/query-view';
import { openSheet } from '@/sheets/open-sheet';

import { whoIsOlder } from '../changes/change-queries';
import { nameAndFolder } from '../changes/counts';
import { LineCounts } from '../sessions/steps/diff-view';

import { useTakeBackLook, useTakeTurnBack } from './take-back-queries';
import {
  commitsStay,
  countsAsTheAgents,
  filesChange,
  othersStay,
  reasons,
  whatHappens,
  whyItStays,
  wordsFor,
  type NextStep,
} from './take-back-text';

const sheetId = 'take-back-sheet';
const mostShown = 8;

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

type FileLineProps = {
  readonly path: string;
  readonly about: string;
  readonly added?: number;
  readonly removed?: number;
};

function FileLine({ path, about, added = 0, removed = 0 }: FileLineProps) {
  const { name, folder } = nameAndFolder(path);
  return (
    <XStack items="center" gap="$2">
      <YStack flex={1} minW={0}>
        <Text fontSize="$3" numberOfLines={1}>
          {revealHidden(name)}
        </Text>
        <Text fontSize="$1" color="$textMuted" numberOfLines={oneLineOrTwo()}>
          {revealHidden([about, folder].filter(Boolean).join(' · '))}
        </Text>
      </YStack>
      <LineCounts added={added} removed={removed} />
    </XStack>
  );
}

function More({ count }: { readonly count: number }) {
  if (count === 0) return null;
  return (
    <Text fontSize="$2" color="$textMuted">
      {plural(count, { one: '# file more', other: '# files more' })}
    </Text>
  );
}

function Files({ look }: { readonly look: AgentTakeBack }) {
  const { files, unlisted, added, removed } = look;
  const shown = files.slice(0, mostShown);
  if (shown.length === 0) return null;
  return (
    <YStack gap="$2">
      <XStack items="center" gap="$2">
        <Text flex={1} fontWeight="600">
          {filesChange(look)}
        </Text>
        <LineCounts added={added} removed={removed} />
      </XStack>
      {shown.map((file) => (
        <FileLine key={file.path} {...file} about={whatHappens[file.kind]} />
      ))}
      <More count={files.length - shown.length + unlisted} />
    </YStack>
  );
}

function Stays({ look: { stays, staysUnlisted } }: { readonly look: AgentTakeBack }) {
  const shown = stays.slice(0, mostShown);
  if (shown.length === 0) return null;
  return (
    <YStack gap="$2">
      <Text fontWeight="600">{t`Stays as it is`}</Text>
      {shown.map(({ path, reason }) => (
        <FileLine key={path} path={path} about={reasons[reason]} />
      ))}
      <More count={stays.length - shown.length + staysUnlisted} />
    </YStack>
  );
}

type LookProps = TakeBackRequest & { readonly look: AgentTakeBack };

function Look({ sessionId, step, look }: LookProps) {
  const open = useStillShown();
  const { mutateOnce, isPending, data, error } = useTakeTurnBack(sessionId);
  const words = wordsFor(step);
  const { obstacle, state, turn } = look;
  const isAnother = !obstacle && turn !== step.turn;
  const isChanged = data?.takenBack === false && !obstacle;
  const left = [countsAsTheAgents(step, look), othersStay(look), commitsStay(look)].filter(
    (line) => line !== undefined,
  );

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
        <Files look={look} />
      )}
      <Stays look={look} />
      {left.map((line) => (
        <Text key={line} fontSize="$2" color="$textMuted">
          {line}
        </Text>
      ))}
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
  const query = useTakeBackLook(request.sessionId);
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
