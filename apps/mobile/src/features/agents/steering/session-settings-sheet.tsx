import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';

import { BottomSheet, confirm, Reveal, Text } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { openSheet } from '@/sheets/open-sheet';

import { AllowanceChoice } from '../allowance/allowance-choice';
import { useChangeAllowance } from '../allowance/allowance-queries';
import { allowanceOf, isSameAllowance } from '../allowance/allowance-words';
import { effortsFor, fittingEffort } from '../efforts';
import { OfferEverything } from '../everything/offer-everything';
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

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'session-settings-sheet': SheetDefinition<{ payload: SettingsRequest }>;
  }
}

export function openSettings(session: AgentSession) {
  void openSheet(sheetId, { session });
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
      <Text fontSize="$2" color="$textMuted">{t`Runs now`}</Text>
      {words ? <Text fontWeight="600">{words}</Text> : null}
      {instead ? <Text>{`${instead}.`}</Text> : null}
    </YStack>
  );
}

function SettingsForm({ session }: SettingsRequest) {
  const provider = useSessionProvider(session);
  const [wanted, setWanted] = useState(settingsOf(session));
  const change = useChangeSettings(session.id);
  const form = useSheetForm({ sheetId, fields: [], failed: t`Could not change the session` });
  const organize = useOrganizeSession(session);
  const [atLimit, setAtLimit] = useState(choiceOf(session));
  const before = allowanceOf(session);
  const [allowance, setAllowance] = useState(before);
  const changeAllowance = useChangeAllowance(session.id);
  const efforts = provider ? effortsFor(provider, wanted.model) : [];
  const effort = fittingEffort(wanted.effort, efforts);
  const isLater = session.provider === 'codex' && isInTurn(session);

  const apply = async () => {
    const changes = changesTo(session, { ...wanted, effort });
    const isNewChoice = atLimit !== choiceOf(session);
    const isNewAllowance = !isSameAllowance(allowance, before);
    if (Object.keys(changes).length === 0 && !isNewChoice && !isNewAllowance) {
      form.cancel();
      return;
    }
    if (!(await isAllowed(changes.approvalPolicy, session))) return;
    await form.save(async () => {
      if (isNewChoice) await organize.mutateAsync({ handOver: atLimit });
      if (Object.keys(changes).length > 0) await change.mutateAsync(changes);
      if (isNewAllowance) await changeAllowance.mutateAsync(allowance);
      return undefined;
    });
  };

  return (
    <>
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
              ? t`Update tsynapse and ${{ providerName: providerName(session.provider) }} on this computer for this.`
              : undefined
          }
        />
        <OfferEverything session={session} />
        <LimitChoice session={session} choice={atLimit} onChange={setAtLimit} />
        <AllowanceChoice allowance={allowance} before={before} onChange={setAllowance} />
      </YStack>
      <Reveal open={isLater} inGap="$4">
        <Text fontSize="$2" color="$textMuted">{t`Codex goes by this from its next turn on.`}</Text>
      </Reveal>
      <FormButtons
        submitLabel={t`Change`}
        icon="agree"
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
    <BottomSheet id={sheetId} title={t`Change this session`}>
      {payload ? <SettingsForm session={payload.session} /> : null}
    </BottomSheet>
  );
}
