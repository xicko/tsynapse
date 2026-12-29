import { t } from '@lingui/core/macro';
import type { AgentRepairByItself } from '@tsynapse/api';
import { Group, Row, SwitchRow } from '@tsynapse/ui';
import { router } from 'expo-router';

import { useNow } from '@/time/use-now';

import { sessionHref } from '../agent-routes';
import { useComputers } from '../use-computers';

import { isMergeOffered, whenReadyHint } from './merge-words';
import {
  useGitHubRefusal,
  useMergeWhenReady,
  type LoadedPullRequest,
  type PullPlace,
} from './pull-changes';
import { useRepairByItself } from './pull-repair';
import { repairHint } from './repair-words';

type PullSwitchesProps = {
  readonly place: PullPlace;
  readonly pull: LoadedPullRequest;
  readonly old: boolean;
};

type RepairProps = Omit<PullSwitchesProps, 'pull'> & { readonly repair: AgentRepairByItself };

function RepairByItself({ place, repair, old }: RepairProps) {
  const now = useNow();
  const { turn, isPending, canStart } = useRepairByItself(place, repair.most);
  return (
    <SwitchRow
      label={t`Repair by itself`}
      icon="repair"
      hint={repairHint(repair, now)}
      value={repair.on}
      saving={isPending}
      disabled={!repair.on && (!canStart || old)}
      onChange={(on) => void turn(on)}
    />
  );
}

function MergeWhenReady({ place, pull, old }: PullSwitchesProps) {
  const now = useNow();
  const { loading } = useComputers();
  const { turn, isPending } = useMergeWhenReady(place, pull);
  const refusal = useGitHubRefusal(pull.mayChange);
  const isOn = pull.mergeWhenReady?.on ?? false;
  return (
    <SwitchRow
      label={t`Merge when ready`}
      icon="merge"
      hint={whenReadyHint(pull, now)}
      value={isOn}
      saving={isPending}
      disabled={!isOn && (!pull.mergeWhenReady || loading || old || refusal !== undefined)}
      onChange={(on) => void turn(on)}
    />
  );
}

export function PullSwitches({ place, pull, old }: PullSwitchesProps) {
  const { repairByItself: repair, mergeWhenReady, merge } = pull;
  const mergesByCommand = isMergeOffered(pull) && merge.command !== undefined;
  const isMerge = mergeWhenReady !== undefined || mergesByCommand;
  if (!repair && !isMerge) return null;
  const sessionId = repair?.on ? repair.sessionId : undefined;
  return (
    <Group>
      {repair ? <RepairByItself place={place} repair={repair} old={old} /> : null}
      {sessionId ? (
        <Row
          icon="session"
          title={t`Open the session`}
          onPress={() => router.push(sessionHref(sessionId))}
        />
      ) : null}
      {isMerge ? <MergeWhenReady place={place} pull={pull} old={old} /> : null}
    </Group>
  );
}
