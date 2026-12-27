import type { AgentOpinionChoices, AgentSession } from '@tsynapse/api';
import { Scale } from '@tamagui/lucide-icons';
import { BottomSheet } from '@tsynapse/ui';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { useState } from 'react';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { NeedsUpdate } from '@/components/needs-update';
import { Notice } from '@/components/notice';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';
import { WakeOffer } from '@/features/files/wake-offer';
import { newId } from '@/features/files/transfers/transfer';
import { isMissing } from '@/hub/is-missing';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { useSession } from '../sessions/session-queries';
import { useComputers } from '../use-computers';

import { useAskOpinion, useOpinionChoices, type Judged } from './opinion-queries';
import { judgeName, roomOfJudge, whatItTakes, whoReads } from './opinion-words';

const sheetId = 'ask-opinion-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'ask-opinion-sheet': SheetDefinition<{ payload: Judged }>;
  }
}

type AskFormProps = { readonly judged: Judged; readonly choices: AgentOpinionChoices };

function AskForm({ judged, choices: { items, textTokens } }: AskFormProps) {
  const now = useNow();
  const [picked, setPicked] = useState<string>();
  const [key] = useState(() => newId('request'));
  const { mutateAsync } = useAskOpinion(judged);
  const form = useSheetForm({ sheetId, fields: [], failed: 'Nobody was asked' });
  const able = items.filter(({ obstacle }) => !obstacle);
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
      <SheetScroll>
        {chosen ? null : (
          <Notice
            title="Nobody can look at it now"
            message={items.length === 0 ? 'No agent program is on this computer.' : undefined}
          />
        )}
        {items.length > 0 ? (
          <ChoiceList
            label="Who is asked"
            choices={items.map((choice) => ({
              value: choice.provider,
              label: judgeName(choice),
              explanation: roomOfJudge(choice, now),
              disabled: Boolean(choice.obstacle),
            }))}
            selected={chosen?.provider}
            onSelect={setPicked}
          />
        ) : null}
        {chosen ? (
          <YStack gap="$1">
            <Text fontSize="$3">{whatItTakes(chosen, textTokens)}</Text>
            <Text fontSize="$3" color="$textMuted">
              {whoReads(chosen, judged.about.approvalId !== undefined)}
            </Text>
          </YStack>
        ) : null}
      </SheetScroll>
      <FormButtons
        submitLabel="Ask"
        icon={Scale}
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
        <Notice title={`${computers.nameOf(session.nodeId)} is not connected`} />
        <WakeOffer computer={computer} inGap="$4" then="Then another agent can be asked." />
      </YStack>
    );
  }
  if (isMissing(choices.error)) return <NeedsUpdate />;
  return (
    <QueryView
      query={choices}
      loading="Looking who has room…"
      failed="Could not find out who can be asked"
      fits="content"
    >
      {(found) => <AskForm judged={judged} choices={found} />}
    </QueryView>
  );
}

function JudgedSheet(judged: Judged) {
  const { data: session } = useSession(judged.sessionId);
  return (
    <BottomSheet id={sheetId} title="Second opinion">
      {session ? <WhoCan judged={judged} session={session} /> : null}
    </BottomSheet>
  );
}

export function AskOpinionSheet({ payload }: SheetProps<'ask-opinion-sheet'>) {
  return payload ? <JudgedSheet {...payload} /> : null;
}
