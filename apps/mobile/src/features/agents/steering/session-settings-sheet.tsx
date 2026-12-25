import type { AgentSession } from '@tsynapse/api';
import { Check } from '@tamagui/lucide-icons';
import { BottomSheet, confirm, Reveal } from '@tsynapse/ui';
import { useState } from 'react';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';

import { effortsFor, fittingEffort } from '../efforts';
import { choiceOf } from '../hand-over/hand-over-words';
import { LimitChoice } from '../hand-over/session-hand-over';
import { isInTurn } from '../live/in-turn';
import { insteadOfAuto, providerName, type ApprovalPolicy } from '../names';
import { useOrganizeSession } from '../organize/organize-queries';
import { effortOf, modelOf } from '../running-model';
import { useSession } from '../sessions/session-queries';
import { EffortChoice } from '../start/effort-choice';
import { ModelChoice } from '../start/model-choice';
import { PolicyChoice } from '../start/policy-choice';
import { isOffered, useSessionProvider } from '../use-providers';

import { changesTo, goesBeyond, policiesFor, questionBefore, settingsOf } from './settings';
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

function RunsNow({ session }: SettingsRequest) {
  const provider = useSessionProvider(session);
  const { data = session } = useSession(session.id);
  const instead = insteadOfAuto(data);
  if (!data.runningModel && !instead) return null;
  const model = data.runningModel ? modelOf(data, provider) : undefined;
  const words = [model, model && effortOf(data)].filter(Boolean).join(' · ');
  return (
    <YStack gap="$1">
      <Text fontSize="$2" color="$textMuted">
        Runs now
      </Text>
      {words ? <Text fontWeight="600">{words}</Text> : null}
      {instead ? <Text>{`${instead}.`}</Text> : null}
    </YStack>
  );
}

function SettingsForm({ session }: SettingsRequest) {
  const provider = useSessionProvider(session);
  const [wanted, setWanted] = useState(settingsOf(session));
  const change = useChangeSettings(session.id);
  const form = useSheetForm({ sheetId, fields: [], failed: 'Could not change the session' });
  const organize = useOrganizeSession(session);
  const [atLimit, setAtLimit] = useState(choiceOf(session));
  const efforts = provider ? effortsFor(provider, wanted.model) : [];
  const effort = fittingEffort(wanted.effort, efforts);
  const isLater = session.provider === 'codex' && isInTurn(session);

  const apply = async () => {
    const changes = changesTo(session, { ...wanted, effort });
    const isNewChoice = atLimit !== choiceOf(session);
    if (Object.keys(changes).length === 0 && !isNewChoice) {
      form.cancel();
      return;
    }
    if (!(await isAllowed(changes.approvalPolicy, session))) return;
    await form.save(async () => {
      if (isNewChoice) await organize.mutateAsync({ handOver: atLimit });
      if (Object.keys(changes).length > 0) await change.mutateAsync(changes);
      return undefined;
    });
  };

  return (
    <>
      <SheetScroll>
        <YStack gap="$5">
          <RunsNow session={session} />
          <ModelChoice
            models={provider?.models ?? []}
            model={wanted.model}
            onChange={(model) => setWanted({ ...wanted, model })}
            canBeDefault={!session.model}
          />
          <EffortChoice
            efforts={efforts}
            effort={effort}
            inGap="$5"
            onChange={(chosen) => setWanted({ ...wanted, effort: chosen })}
            canBeDefault={false}
          />
          <PolicyChoice
            policy={wanted.policy}
            offered={policiesFor(session)}
            onChange={(policy) => setWanted({ ...wanted, policy: policy ?? wanted.policy })}
            problem={
              wanted.policy === 'auto' && !isOffered(provider, 'auto')
                ? `Not possible yet here. Update tsyn and ${providerName(session.provider)} on this computer.`
                : undefined
            }
          />
          <LimitChoice session={session} choice={atLimit} onChange={setAtLimit} />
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
