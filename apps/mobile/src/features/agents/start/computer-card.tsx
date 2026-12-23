import type { AgentProvider, Node } from '@tsynapse/api';
import { Plus } from '@tamagui/lucide-icons';
import { Button, Card, PlatformIcon, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { sentence, type Obstacle } from '@/features/nodes/capabilities';
import type { Answer } from '@/hub/unwrap';

import { providerName } from '../names';
import { Notice } from '../notice';
import { PlainText } from '../text/plain-text-view';

import { ChoiceRow } from './choice-row';
import { firstChoice, type ComputerChoice } from './choices';
import type { StartOption } from './start-options';

type ChoiceProps = {
  readonly choice: ComputerChoice;
  readonly onChange: (choice: ComputerChoice) => void;
};

type AgentsProps = ChoiceProps & { readonly agents: readonly Answer<AgentProvider>[] };

type FoldersProps = ChoiceProps & {
  readonly missing: readonly string[];
  readonly roots: readonly string[];
  readonly recent: readonly string[];
};

function AgentChoice({ agents, choice, onChange }: AgentsProps) {
  return (
    <YStack role="radiogroup" aria-label="Agent">
      {agents.map(({ name, version }) => (
        <ChoiceRow
          key={name}
          kind="radio"
          label={`${providerName(name)} ${version}`}
          chosen={choice.provider === name}
          onPress={() => onChange({ ...choice, provider: name, model: '' })}
        />
      ))}
    </YStack>
  );
}

function OtherFolder({
  roots,
  onAdd,
}: {
  roots: readonly string[];
  onAdd: (path: string) => void;
}) {
  const [path, setPath] = useState(roots[0] ? `${roots[0]}/` : '');
  const add = () => {
    if (path.trim()) onAdd(path.trim());
  };
  return (
    <XStack gap="$2" items="flex-end">
      <YStack flex={1} minW={0}>
        <TextField
          label="Another folder in one of these"
          value={path}
          onChangeText={setPath}
          onSubmitEditing={add}
          autoCapitalize="none"
          autoCorrect={false}
          autoComplete="off"
          returnKeyType="done"
        />
      </YStack>
      <Button onPress={add}>Add</Button>
    </XStack>
  );
}

function FolderChoice({ roots, missing, recent, choice, onChange }: FoldersProps) {
  const { directories } = choice;
  const folders = [...new Set([...roots, ...recent, ...directories])];
  const toggle = (folder: string) =>
    onChange({
      ...choice,
      directories: directories.includes(folder)
        ? directories.filter((other) => other !== folder)
        : [...directories, folder],
    });
  const add = (folder: string) =>
    onChange({ ...choice, directories: [...new Set([...directories, folder])] });
  return (
    <YStack role="group" aria-label="Folders">
      {folders.map((folder) => (
        <ChoiceRow
          key={folder}
          kind="checkbox"
          code
          label={folder}
          chosen={directories.includes(folder)}
          onPress={() => toggle(folder)}
        />
      ))}
      {missing.length > 0 ? (
        <PlainText px="$2" fontSize="$2" color="$textMuted">
          {`Cannot be opened now: ${missing.join(', ')}`}
        </PlainText>
      ) : null}
      <MoreOptions choice={choice} onChange={onChange} roots={roots} onAdd={add} />
    </YStack>
  );
}

type MoreOptionsProps = ChoiceProps & {
  readonly roots: readonly string[];
  readonly onAdd: (folder: string) => void;
};

function MoreOptions({ choice, onChange, roots, onAdd }: MoreOptionsProps) {
  const [open, setOpen] = useState(choice.model !== '');
  if (!open) {
    return (
      <Button look="ghost" self="flex-start" px="$2" icon={Plus} onPress={() => setOpen(true)}>
        Another folder or model
      </Button>
    );
  }
  return (
    <YStack gap="$3" p="$2">
      <OtherFolder roots={roots} onAdd={onAdd} />
      <TextField
        label="Model"
        placeholder="The default of the agent"
        value={choice.model}
        onChangeText={(model) => onChange({ ...choice, model })}
        autoCapitalize="none"
        autoCorrect={false}
        autoComplete="off"
        maxLength={100}
      />
    </YStack>
  );
}

type ComputerCardProps = {
  readonly option: StartOption;
  readonly recent: readonly string[];
  readonly choice: ComputerChoice | undefined;
  readonly onChange: (choice: ComputerChoice | undefined) => void;
};

type UnusableComputerProps = { readonly node: Node; readonly obstacle: Obstacle };

function UnusableComputer({ node, obstacle }: UnusableComputerProps) {
  return (
    <Card>
      <XStack gap="$3" items="center">
        <PlatformIcon platform={node.os} />
        <YStack flex={1} minW={0}>
          <Text fontWeight="600" color="$textMuted">
            {node.displayName}
          </Text>
          <Text fontSize="$2" fontWeight="500" color="$warningText">
            {obstacle.title}
          </Text>
        </YStack>
      </XStack>
      <PlainText fontSize="$2" color="$textMuted">
        {obstacle.help}
      </PlainText>
    </Card>
  );
}

export function ComputerCard({ option, recent, choice, onChange }: ComputerCardProps) {
  const { node, agents, obstacle } = option;
  if (obstacle) return <UnusableComputer node={node} obstacle={obstacle} />;
  const agent = agents.find(({ name }) => name === choice?.provider) ?? agents[0];
  return (
    <Card p="$2" borderColor={choice ? '$infoBorder' : '$borderColor'}>
      <ChoiceRow
        kind="checkbox"
        label={node.displayName}
        explanation={agents.map(({ name }) => providerName(name)).join(', ')}
        chosen={choice !== undefined}
        onPress={() => onChange(choice ? undefined : firstChoice(option))}
      >
        <PlatformIcon platform={node.os} />
      </ChoiceRow>
      {choice && agent ? (
        <YStack pl="$4" gap="$2">
          {agents.length > 1 ? (
            <AgentChoice agents={agents} choice={choice} onChange={onChange} />
          ) : null}
          {agent.problem ? (
            <Notice
              title={`${providerName(agent.name)} will probably not start`}
              message={sentence(agent.problem)}
            />
          ) : null}
          <FolderChoice
            roots={agent.directories}
            missing={agent.missing ?? []}
            recent={recent}
            choice={choice}
            onChange={onChange}
          />
        </YStack>
      ) : null}
    </Card>
  );
}
