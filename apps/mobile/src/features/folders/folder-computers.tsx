import type { Folder, FolderCheck } from '@tsynapse/api';
import { FieldNote, PlatformIcon, Reveal, TextField } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';

import { ChoiceRow } from '@/features/agents/start/choice-row';
import { sentence } from '@/features/nodes/capabilities';

import { longestPath, type FolderDraft } from './folder-draft';
import { contentsOf, type Helper } from './folder-text';

const besideTheMark = 40;

type ComputersProps = {
  readonly helpers: readonly Helper[];
  readonly folder: Folder | undefined;
  readonly draft: FolderDraft;
  readonly checks: readonly FolderCheck[];
  readonly onChange: (part: Partial<FolderDraft>) => void;
};

type ComputerProps = {
  readonly helper: Helper;
  readonly heldAt: string | undefined;
  readonly chosen: boolean;
  readonly check: FolderCheck | undefined;
  readonly onPress: () => void;
};

function noteOf({ heldAt, chosen, check }: Omit<ComputerProps, 'helper' | 'onPress'>) {
  if (heldAt !== undefined) {
    return chosen ? heldAt : 'It keeps its files and gets no more changes.';
  }
  if (!chosen) return undefined;
  if (!check) return 'Looking at the place…';
  return check.refusal ? check.path : `${check.path}\n${contentsOf(check)}`;
}

function Computer({ helper: { node }, onPress, ...facts }: ComputerProps) {
  const { chosen, check } = facts;
  const refusal = chosen && check?.refusal ? sentence(check.refusal) : undefined;
  const note = noteOf(facts);
  return (
    <YStack>
      <ChoiceRow
        kind="checkbox"
        label={node.displayName}
        {...(note ? { explanation: note } : {})}
        chosen={chosen}
        onPress={onPress}
      >
        <PlatformIcon platform={node.os} />
      </ChoiceRow>
      <YStack pl={besideTheMark} pr="$2">
        <FieldNote error={refusal} />
      </YStack>
    </YStack>
  );
}

export function FolderComputers({ helpers, folder, draft, checks, onChange }: ComputersProps) {
  const { chosen } = draft;
  const heldAt = (nodeId: string) =>
    folder?.computers.find((computer) => computer.nodeId === nodeId)?.path;
  const shown = helpers.filter(
    ({ node, obstacle }) => obstacle === undefined || heldAt(node.id) !== undefined,
  );
  const toggle = (nodeId: string) =>
    onChange({
      chosen: chosen.includes(nodeId)
        ? chosen.filter((other) => other !== nodeId)
        : [...chosen, nodeId],
    });
  return (
    <YStack role="group" aria-label="Computers" gap="$1">
      <Text fontSize="$3" color="$textMuted">
        Computers
      </Text>
      {shown.map((helper) => (
        <Computer
          key={helper.node.id}
          helper={helper}
          heldAt={heldAt(helper.node.id)}
          chosen={chosen.includes(helper.node.id)}
          check={checks.find(({ nodeId }) => nodeId === helper.node.id)}
          onPress={() => toggle(helper.node.id)}
        />
      ))}
    </YStack>
  );
}

type PlacesProps = Omit<ComputersProps, 'folder'> & { readonly joining: readonly string[] };

export function FolderPlaces({ helpers, joining, draft, checks, onChange }: PlacesProps) {
  const { places } = draft;
  return (
    <YStack gap="$3">
      {helpers.map(({ node: { id, displayName } }) => (
        <Reveal key={id} open={joining.includes(id)} inGap="$3">
          <TextField
            label={`Place on ${displayName}`}
            placeholder={checks.find(({ nodeId }) => nodeId === id)?.path ?? '~/Synced'}
            value={places[id] ?? ''}
            maxLength={longestPath}
            autoCapitalize="none"
            autoCorrect={false}
            autoComplete="off"
            onChangeText={(path) => onChange({ places: { ...places, [id]: path } })}
          />
        </Reveal>
      ))}
      <Text fontSize="$2" color="$textMuted">
        ~ is the home folder. A place that you leave empty stays as it is shown.
      </Text>
    </YStack>
  );
}
