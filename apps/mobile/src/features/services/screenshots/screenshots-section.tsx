import { FolderOpen } from '@tamagui/lucide-icons';
import { ChoiceGroup, Group, Reveal, Row, SwitchRow } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';
import type { Screenshots, ScreenshotState } from 'tsynapse-native';

import { Hint } from '../service-rows';
import { beforeTurningOn, noComputer, obstacleText } from './screenshot-texts';
import { useComputersForFiles, type Computer } from './use-computers';
import { useScreenshots } from './use-screenshots';

type SendingProps = {
  readonly state: ScreenshotState;
  readonly computers: readonly Computer[];
  readonly onChoose: (computer: Computer) => void;
};

const chosenOf = ({ computer }: ScreenshotState, computers: readonly Computer[]): Computer =>
  computers.find(({ id }) => id === computer.id) ?? computer;

function Sending({ state, computers, onChoose }: SendingProps) {
  const { obstacle } = state;
  const { id, name } = chosenOf(state, computers);
  const isOffered = computers.some((computer) => computer.id === id);
  const offered = isOffered ? computers : [state.computer, ...computers];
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
    </YStack>
  );
}

export function ScreenshotsSection({ screenshots }: { readonly screenshots: Screenshots }) {
  const { state, sendTo, stop, isPending } = useScreenshots(screenshots);
  const computers = useComputersForFiles();
  const [first] = computers ?? [];
  if (state === undefined || (state === null && !computers)) return null;
  const target = state ? chosenOf(state, computers ?? []) : first;
  const change = (on: boolean) => {
    if (!on) stop();
    else if (first) sendTo(first);
  };
  return (
    <YStack gap="$2">
      {target ? (
        <Group>
          <SwitchRow
            label={`Send new screenshots to ${target.name}`}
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
        <Hint>{first ? beforeTurningOn : noComputer}</Hint>
      )}
    </YStack>
  );
}
