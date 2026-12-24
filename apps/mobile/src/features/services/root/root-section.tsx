import { History, RotateCcw } from '@tamagui/lucide-icons';
import { confirm, Group, Reveal, Row, Section, SwitchRow } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, YStack } from 'tamagui';
import type { PhoneRoot, RootState } from 'tsynapse-native';

import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { Hint } from '../service-rows';
import { nameOf, textOf, whatRootDoes } from './root-texts';
import { rootIsOn, useRootSwitch } from './use-root';

type RootSectionProps = {
  readonly phoneRoot: PhoneRoot;
  readonly root: RootState;
  readonly onChanged: () => void;
};

const explanations: Readonly<Record<RootState['use'], string>> = {
  off: whatRootDoes,
  on: 'tsynapse sets itself up, installs its updates and repairs what Android stops. What you take away in the settings of Android stays away.',
  refused:
    'Your root app does not allow it any more, so everything works the way without root. Turn the switch on to ask again.',
  gone: 'This phone has no root at the moment, so everything works the way without it.',
};

function askToTurnOff(): Promise<boolean> {
  return confirm({
    title: 'Stop using root?',
    message:
      'tsynapse closes the port of ADB if it opened it, and takes its module away. ' +
      'What it was allowed stays allowed, and you can change that in the settings of Android. ' +
      'Updates and repairs need your tap again.',
    confirmLabel: 'Stop using root',
  });
}

function LeftAlone({ phoneRoot, root, onChanged }: RootSectionProps) {
  const setUp = (step: RootState['leftAlone'][number]) =>
    void phoneRoot.setUp(step).then(onChanged, onChanged);
  return (
    <YStack gap="$2">
      <Hint>
        These are missing, because you took them away in Android or Android refused them. tsynapse
        does not touch what you took away.
      </Hint>
      <Group>
        {[...root.leftAlone, ...root.failed].map((step) => (
          <Row
            key={step}
            title={nameOf(step)}
            detail="Press to set it up with root"
            icon={RotateCcw}
            onPress={() => setUp(step)}
          />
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
  const note = isAsking ? 'Waiting for root. Your root app may ask you.' : problem;
  return (
    <Section label="Root">
      <Group>
        <SwitchRow
          label="Use root"
          value={use === 'on' || use === 'gone'}
          saving={isPending}
          disabled={isPending}
          onChange={(on) => void change(on)}
        />
        {done.length > 0 ? (
          <Row
            title="What tsynapse did with root"
            icon={History}
            shown={showsDone}
            onPress={() => setShowsDone(!showsDone)}
          />
        ) : null}
      </Group>
      <Reveal open={showsDone && done.length > 0} inGap="$2">
        <DoneWithRoot done={done} />
      </Reveal>
      <Reveal open={note !== undefined} inGap="$2">
        <Text aria-live="polite" px="$4" fontSize="$2" color="$color">
          {note}
        </Text>
      </Reveal>
      <Hint>{explanations[use]}</Hint>
      <Reveal open={rootIsOn(root) && leftAlone.length + failed.length > 0} inGap="$2">
        <LeftAlone phoneRoot={phoneRoot} root={root} onChanged={onChanged} />
      </Reveal>
    </Section>
  );
}
