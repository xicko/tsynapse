import { Group, SwitchRow } from '@tsynapse/ui';

import { useNow } from '@/time/use-now';

import { useComputers } from '../use-computers';

import { isMergeOffered, whenReadyHint } from './merge-words';
import { useMergeWhenReady, type LoadedPullRequest, type PullPlace } from './pull-changes';

type MergeWhenReadyProps = {
  readonly place: PullPlace;
  readonly pull: LoadedPullRequest;
  readonly old: boolean;
};

export function MergeWhenReady({ place, pull, old }: MergeWhenReadyProps) {
  const now = useNow();
  const { loading } = useComputers();
  const { turn, isPending } = useMergeWhenReady(place, pull);
  const { mergeWhenReady, merge } = pull;
  const isOn = mergeWhenReady?.on ?? false;
  const byCommand = isMergeOffered(pull) && merge.command !== undefined;
  if (!mergeWhenReady && !byCommand) return null;
  return (
    <Group>
      <SwitchRow
        label="Merge when ready"
        hint={whenReadyHint(pull, now)}
        value={isOn}
        saving={isPending}
        disabled={!isOn && (byCommand || loading || old)}
        onChange={(on) => void turn(on)}
      />
    </Group>
  );
}
