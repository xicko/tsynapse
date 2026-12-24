import type { AgentSession } from '@tsynapse/api';
import { Check } from '@tamagui/lucide-icons';
import { BottomSheet, ChoiceGroup, confirm, Reveal } from '@tsynapse/ui';
import { useState } from 'react';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';

import { isInTurn } from '../live/in-turn';
import type { ApprovalPolicy } from '../names';
import { ModelChoice } from '../start/model-choice';
import { PolicyChoice } from '../start/policy-choice';
import { useSessionProvider } from '../use-providers';

import {
  changesTo,
  effortName,
  effortsFor,
  fittingEffort,
  goesBeyond,
  policiesFor,
  questionBefore,
  settingsOf,
} from './settings';
import { useChangeSettings } from './use-change-settings';

const sheetId = 'session-settings-sheet';

type SettingsRequest = { readonly session: AgentSession };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'session-settings-sheet': SheetDefinition<{ payload: SettingsRequest }>;
  }
}

export function openSettings(session: AgentSession) {
  void SheetManager.show(sheetId, { payload: { session } });
}

async function isAllowed(policy: ApprovalPolicy | undefined, { begunPolicy }: AgentSession) {
  if (!policy || !begunPolicy || !goesBeyond(policy, begunPolicy)) return true;
  return confirm(questionBefore(policy, begunPolicy));
}

function SettingsForm({ session }: SettingsRequest) {
  const provider = useSessionProvider(session);
  const [wanted, setWanted] = useState(settingsOf(session));
  const change = useChangeSettings(session.id);
  const form = useSheetForm({ sheetId, fields: [], failed: 'Could not change the session' });
  const efforts = provider ? effortsFor(provider, wanted.model) : [];
  const effort = fittingEffort(wanted.effort, efforts);
  const isLater = session.provider === 'codex' && isInTurn(session);

  const apply = async () => {
    const changes = changesTo(session, { ...wanted, effort });
    if (Object.keys(changes).length === 0) {
      form.cancel();
      return;
    }
    if (!(await isAllowed(changes.approvalPolicy, session))) return;
    await form.save(async () => {
      await change.mutateAsync(changes);
      return undefined;
    });
  };

  return (
    <>
      <SheetScroll>
        <YStack gap="$5">
          <ModelChoice
            models={provider?.models ?? []}
            model={wanted.model}
            onChange={(model) => setWanted({ ...wanted, model })}
            canBeDefault={!session.model}
          />
          {efforts.length > 0 ? (
            <ChoiceGroup
              label="Effort"
              choices={efforts.map((value) => ({ value, label: effortName(value) }))}
              selected={effort}
              onSelect={(chosen) => setWanted({ ...wanted, effort: chosen })}
              hint={effort ? undefined : 'The agent uses its default until you choose one.'}
            />
          ) : null}
          <PolicyChoice
            policy={wanted.policy}
            offered={policiesFor(session)}
            onChange={(policy) => setWanted({ ...wanted, policy })}
          />
        </YStack>
      </SheetScroll>
      <Reveal open={isLater} inGap="$4">
        <Text fontSize="$2" color="$textMuted">
          Codex goes by this from its next turn on.
        </Text>
      </Reveal>
      <FormButtons
        submitLabel="Change"
        busyLabel="Changing…"
        icon={Check}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={() => void apply()}
      />
    </>
  );
}

export function SessionSettingsSheet({ payload }: SheetProps<'session-settings-sheet'>) {
  return (
    <BottomSheet id={sheetId} title="Change this session">
      {payload ? <SettingsForm session={payload.session} /> : null}
    </BottomSheet>
  );
}
