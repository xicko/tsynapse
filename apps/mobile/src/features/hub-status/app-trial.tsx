import { t } from '@lingui/core/macro';
import type { AppTrial } from '@tsynapse/api';
import { confirm, pictures, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { WideButton } from '@/components/wide-button';
import { FactRow, FactSection } from '@/features/devices/fact-section';
import { LatePart } from '@/queries/late-part';
import { useTellMissing } from '@/queries/missing-parts';
import { minutesOnScreen } from '@/releases/minutes-on-screen';
import { untilTime } from '@/time/format-time';

import { useAppTrial, useGiveApp } from './app-trial-queries';

type Told = { readonly trial: AppTrial; readonly first: string; readonly now: number };

function whatFollows({ trial, first, now }: Told): string {
  const { state, installed, passesAt } = trial;
  if (state === 'failed') {
    return t`The other phones keep the version they have until a repaired one is on the hub.`;
  }
  if (state === 'silent') {
    return t`Open tsynapse on ${first}. The other phones wait until it connects again.`;
  }
  if (!installed) return t`The other phones follow when it has run on ${first}.`;
  const sooner = t`The other phones follow sooner when you open tsynapse on ${first}.`;
  if (!passesAt) return sooner;
  const latest = untilTime(passesAt, now);
  return [sooner, t`Otherwise they get it ${latest}.`].join(' ');
}

function howItRuns({ state, installed, ...times }: AppTrial): string {
  if (state === 'failed') return t`Fails`;
  if (state === 'silent') return t`Not connected since the install`;
  return installed ? minutesOnScreen(times) : t`Not installed yet`;
}

const shownStates: readonly AppTrial['state'][] = ['trying', 'silent', 'failed'];

const giveAnyway = (first: string, state: AppTrial['state']) =>
  confirm({
    title: t`Give it to all phones anyway?`,
    message:
      state === 'silent'
        ? t`${first} has not connected since the install. The app may not start on the others either, and Android does not go back.`
        : t`It fails on ${first}, and it can fail on the others too. Android does not go back to an older version by itself.`,
    confirmLabel: t`Give it to all`,
    icon: 'phone',
    because: 'lost',
  });

type TrialProps = { readonly trial: AppTrial; readonly now: number };

function Trial({ trial, now }: TrialProps) {
  const give = useGiveApp();
  const first = trial.triedBy?.name ?? t`one phone`;
  const { versionCode = 0 } = trial;
  const giveIt = async () => {
    if (trial.state !== 'trying' && !(await giveAnyway(first, trial.state))) return;
    give.mutate(versionCode);
  };
  return (
    <YStack gap="$2">
      <FactSection title={t`New Android app`}>
        <FactRow label={t`Version`} icon="version" value={trial.version} />
        <FactRow label={t`First on`} icon="phone" value={first} />
        <FactRow label={t`On the screen there`} icon="since" value={howItRuns(trial)} />
        <FactRow
          label={t`Waiting`}
          icon="devices"
          value={trial.waiting.map(({ name }) => name).join(', ')}
        />
      </FactSection>
      <Text px="$1" fontSize="$2" color="$textMuted" aria-live="polite">
        {whatFollows({ trial, first, now })}
      </Text>
      <WideButton
        look="outline"
        icon={pictures.send}
        busy={give.isPending}
        onPress={() => void giveIt()}
      >
        {t`Give it to all now`}
      </WideButton>
    </YStack>
  );
}

const isShown = ({ state, waiting }: AppTrial) => shownStates.includes(state) && waiting.length > 0;

export function AppTrialSection({ now }: Pick<TrialProps, 'now'>) {
  const query = useAppTrial();
  useTellMissing(query, t`the new Android app`);
  const trial = query.data && isShown(query.data) ? query.data : undefined;
  return (
    <LatePart
      isHere={trial !== undefined}
      label={t`New Android app`}
      detail={trial ? howItRuns(trial) : ''}
      icon="phone"
      inGap="$5"
    >
      {trial ? <Trial trial={trial} now={now} /> : null}
    </LatePart>
  );
}
