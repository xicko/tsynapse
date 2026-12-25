import { FolderOpen } from '@tamagui/lucide-icons';
import { ChoiceGroup, Group, Reveal, Row, Section, SwitchRow } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';
import type { Screenshots, ScreenshotState } from 'tsynapse-native';

import { useNow } from '@/time/use-now';

import { Hint } from '../service-rows';
import { beforeTurningOn, noComputer, obstacleText, placeText, sentText } from './screenshot-texts';
import { useComputersForFiles, type Computer } from './use-computers';
import { useScreenshots } from './use-screenshots';

type SendingProps = {
  readonly state: ScreenshotState;
  readonly computers: readonly Computer[];
  readonly onChoose: (computer: Computer) => void;
};

function Sending({ state, computers, onChoose }: SendingProps) {
  const now = useNow();
  const { obstacle } = state;
  const known = computers.find(({ id }) => id === state.computer.id);
  const { id, name } = known ?? state.computer;
  const offered = known ? computers : [state.computer, ...computers];
  const choose = (chosenId: string) => {
    const chosen = offered.find((computer) => computer.id === chosenId);
    if (chosen && chosen.id !== id) onChoose(chosen);
  };
  return (
    <YStack gap="$3">
      {offered.length > 1 ? (
        <YStack px="$4">
          <ChoiceGroup
            label="Computer"
            choices={offered.map((one) => ({ value: one.id, label: one.name }))}
            selected={id}
            onSelect={choose}
          />
        </YStack>
      ) : null}
      <Reveal open={obstacle !== null} inGap="$3">
        <Text aria-live="polite" px="$4" fontSize="$2" color="$color">
          {obstacle ? obstacleText(obstacle, name) : null}
        </Text>
      </Reveal>
      {obstacle?.reason === 'no-access' ? (
        <Group>
          <Row
            title="Choose the folder again"
            icon={FolderOpen}
            onPress={() => onChoose({ id, name })}
          />
        </Group>
      ) : null}
      <Hint>
        {sentText(state, now)} {placeText(name)}
      </Hint>
    </YStack>
  );
}

export function ScreenshotsSection({ screenshots }: { readonly screenshots: Screenshots }) {
  const { state, sendTo, stop, isPending } = useScreenshots(screenshots);
  const computers = useComputersForFiles();
  const [first] = computers ?? [];
  if (state === undefined || (state === null && !computers)) return null;
  const change = (on: boolean) => {
    if (!on) stop();
    else if (first) sendTo(first);
  };
  return (
    <Section label="Screenshots">
      {state || first ? (
        <Group>
          <SwitchRow
            label="Send new screenshots to a computer"
            value={state !== null}
            saving={isPending}
            disabled={isPending}
            onChange={change}
          />
        </Group>
      ) : null}
      {state ? (
        <Sending state={state} computers={computers ?? []} onChoose={sendTo} />
      ) : (
        <Hint>{first ? beforeTurningOn(first.name) : noComputer}</Hint>
      )}
    </Section>
  );
}
