import { t } from '@lingui/core/macro';
import { confirm, Group, Reveal, Row, SwitchRow, Text } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';
import type { PhoneRoot, RootState } from 'tsynapse-native';

import { explains } from '@/explained/explained-sheet';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { Hint } from '../service-rows';
import { nameOf, textOf } from './root-texts';
import { rootIsOn, useRootSwitch } from './use-root';

type RootSectionProps = {
  readonly phoneRoot: PhoneRoot;
  readonly root: RootState;
  readonly onChanged: () => void;
};

const troubles: Readonly<Partial<Record<RootState['use'], string>>> = {
  refused: t`Your root app does not allow it any more. Turn the switch on to ask again.`,
  gone: t`This phone has no root at the moment.`,
};

function askToTurnOff(): Promise<boolean> {
  return confirm({
    title: t`Stop using root?`,
    message: t`tsynapse closes ADB if it opened it. What was allowed stays allowed.`,
    confirmLabel: t`Stop using root`,
    icon: 'stop',
    because: 'lost',
  });
}

function LeftAlone({ phoneRoot, root, onChanged }: RootSectionProps) {
  const setUp = (step: RootState['leftAlone'][number]) =>
    void phoneRoot.setUp(step).then(onChanged, onChanged);
  return (
    <YStack gap="$2">
      <Hint>{t`Android refused these, or you turned them off.`}</Hint>
      <Group>
        {[...root.leftAlone, ...root.failed].map((step) => (
          <Row key={step} title={nameOf(step)} icon="again" onPress={() => setUp(step)} />
        ))}
      </Group>
    </YStack>
  );
}

function DoneWithRoot({ done }: Pick<RootState, 'done'>) {
  const now = useNow();
  return (
    <YStack role="list" gap="$2" pb="$2">
      {[...done].reverse().map((entry) => (
        <YStack key={`${entry.at} ${entry.deed}`} role="listitem" px="$4">
          <Text fontSize="$2" color="$color">
            {textOf(entry)}
          </Text>
          <Text fontSize="$2" color="$textMuted">
            {clockTime(entry.at, now)}
          </Text>
        </YStack>
      ))}
    </YStack>
  );
}

export function RootSection({ phoneRoot, root, onChanged }: RootSectionProps) {
  const [showsDone, setShowsDone] = useState(false);
  const { turnOn, turnOff, isAsking, isPending, problem } = useRootSwitch(phoneRoot);
  const { use, leftAlone, failed, done } = root;
  const change = async (on: boolean) => {
    if (on) turnOn();
    else if (await askToTurnOff()) turnOff();
  };
  const trouble = troubles[use];
  const note = isAsking ? t`Waiting for root. Your root app may ask you.` : problem;
  return (
    <YStack gap="$2">
      <Group>
        <SwitchRow
          label={t`Use root`}
          icon="root"
          value={use === 'on' || use === 'gone'}
          saving={isPending}
          disabled={isPending}
          onInfo={explains('root')}
          onChange={(on) => void change(on)}
        />
        {done.length > 0 ? (
          <Row
            title={t`Done with root`}
            icon="history"
            expanded={showsDone}
            onPress={() => setShowsDone(!showsDone)}
          />
        ) : null}
      </Group>
      <Reveal open={showsDone && done.length > 0} inGap="$2">
        <DoneWithRoot done={done} />
      </Reveal>
      <Reveal open={note !== undefined} inGap="$2">
        <Text role="status" px="$4" fontSize="$2" color="$color">
          {note}
        </Text>
      </Reveal>
      <Reveal open={trouble !== undefined} inGap="$2">
        <Hint>{trouble}</Hint>
      </Reveal>
      <Reveal open={rootIsOn(root) && leftAlone.length + failed.length > 0} inGap="$2">
        <LeftAlone phoneRoot={phoneRoot} root={root} onChanged={onChanged} />
      </Reveal>
    </YStack>
  );
}
