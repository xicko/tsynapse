import { t } from '@lingui/core/macro';
import type { AgentOpinionChoices, AgentSession } from '@tsynapse/api';

import { BottomSheet, Text } from '@tsynapse/ui';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { NeedsUpdate } from '@/components/needs-update';
import { Notice } from '@/components/notice';
import { useSheetForm } from '@/components/use-sheet-form';
import { WakeOffer } from '@/features/files/wake-offer';
import { newId } from '@/features/files/transfers/transfer';
import { isMissing } from '@/hub/is-missing';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { useSession } from '../sessions/session-queries';
import { useComputers } from '../use-computers';

import { useAskOpinion, useOpinionChoices, type Judged } from './opinion-queries';
import { judgeName, roomOfJudge, whatItTakes, whoReads, whyNobody } from './opinion-words';

const sheetId = 'ask-opinion-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'ask-opinion-sheet': SheetDefinition<{ payload: Judged }>;
  }
}

type AskFormProps = { readonly judged: Judged; readonly choices: AgentOpinionChoices };

function AskForm({ judged, choices: { items, textTokens } }: AskFormProps) {
  const now = useNow();
  const [key] = useState(() => newId('request'));
  const { mutateAsync } = useAskOpinion(judged);
  const form = useSheetForm({ sheetId, fields: [], failed: t`Nobody was asked` });
  const able = items.filter(({ obstacle }) => !obstacle);
  const [picked, setPicked] = useState(able[0]?.provider);
  const chosen = able.find(({ provider }) => provider === picked) ?? able[0];

  const ask = () => {
    if (!chosen) return;
    const { provider } = chosen;
    void form.save(async () => {
      await mutateAsync({ provider, key: `${key}-${provider}` });
      return undefined;
    });
  };

  return (
    <>
      {chosen ? (
        <>
          <ChoiceList
            label={t`Who is asked`}
            choices={items.map((choice) => ({
              value: choice.provider,
              label: judgeName(choice),
              explanation: roomOfJudge(choice, now),
              disabled: Boolean(choice.obstacle),
            }))}
            selected={chosen.provider}
            onSelect={setPicked}
          />
          <YStack gap="$1">
            <Text fontSize="$3">{whatItTakes(chosen, textTokens)}</Text>
            <Text fontSize="$3" color="$textMuted">
              {whoReads(chosen, judged.about)}
            </Text>
          </YStack>
        </>
      ) : (
        <Notice title={t`Nobody can look at it now`} message={whyNobody(items, now)} />
      )}
      <FormButtons
        submitLabel={t`Ask`}
        icon="opinion"
        busy={form.busy}
        disabled={!chosen}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={ask}
      />
    </>
  );
}

type WhoCanProps = { readonly judged: Judged; readonly session: AgentSession };

function WhoCan({ judged, session }: WhoCanProps) {
  const computers = useComputers();
  const computer = computers.get(session.nodeId);
  const isAway = computer?.connected === false;
  const choices = useOpinionChoices(judged, !isAway);
  if (isAway) {
    return (
      <YStack gap="$4">
        <Notice title={t`${computers.nameOf(session.nodeId)} is not connected`} />
        <WakeOffer computer={computer} inGap="$4" then={t`Then another agent can be asked.`} />
      </YStack>
    );
  }
  if (isMissing(choices.error)) return <NeedsUpdate />;
  return (
    <QueryView
      query={choices}
      loading={t`Looking who has usage left…`}
      failed={t`Could not find out who can be asked`}
      fits="content"
    >
      {(found) => <AskForm judged={judged} choices={found} />}
    </QueryView>
  );
}

function JudgedSheet(judged: Judged) {
  const { data: session } = useSession(judged.sessionId);
  return (
    <BottomSheet
      id={sheetId}
      title={judged.about.changes ? t`Review the changes` : t`Second opinion`}
    >
      {session ? <WhoCan judged={judged} session={session} /> : null}
    </BottomSheet>
  );
}

export function AskOpinionSheet({ payload }: SheetProps<'ask-opinion-sheet'>) {
  return payload ? <JudgedSheet {...payload} /> : null;
}
