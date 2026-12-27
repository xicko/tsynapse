import type { AgentProvider, Node } from '@tsynapse/api';
import { Plus } from '@tamagui/lucide-icons';
import { Button, Card, FadeIn, Reveal } from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { useState } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { ComputerMark } from '@/features/devices/computer-mark';
import { sentence, type Obstacle } from '@/features/nodes/capabilities';
import type { Answer } from '@/hub/unwrap';

import { LimitsHere } from '../accounts/limits-here';
import { effortsFor } from '../efforts';
import { providerName } from '../names';
import { revealHidden } from '../text/plain-text';
import { PlainText } from '../text/plain-text-view';
import { WorktreeChoice } from '../worktrees/worktree-choice';

import { firstChoice, withBranch, type ComputerChoice } from './choices';
import { EffortChoice } from './effort-choice';
import { FolderFinder } from './folder-finder';
import { ModelChoice } from './model-choice';
import type { StartOption } from './start-options';

type ChoiceProps = {
  readonly choice: ComputerChoice;
  readonly onChange: (choice: ComputerChoice) => void;
};

type AgentsProps = ChoiceProps & { readonly agents: readonly Answer<AgentProvider>[] };

type FoldersProps = ChoiceProps & {
  readonly agent: Answer<AgentProvider>;
  readonly recent: readonly string[];
};

function AgentChoice({ agents, choice, onChange }: AgentsProps) {
  return (
    <ChoiceList
      label="Agent"
      choices={agents.map(({ name, version }) => ({
        value: name,
        label: `${providerName(name)} ${version}`,
      }))}
      selected={choice.provider}
      onSelect={(provider) => onChange({ ...choice, provider, model: '', effort: '' })}
    />
  );
}

function FolderChoice({ agent, recent, choice, onChange }: FoldersProps) {
  const { directories, branches = {} } = choice;
  const { directories: roots, missing = [] } = agent;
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
        <YStack key={folder}>
          <Checkbox
            code
            label={revealHidden(folder)}
            value={directories.includes(folder)}
            onChange={() => toggle(folder)}
          />
          <Reveal open={directories.includes(folder)}>
            {directories.includes(folder) ? (
              <WorktreeChoice
                nodeId={agent.nodeId}
                folder={folder}
                branch={branches[folder]}
                onChange={(branch) => onChange(withBranch(choice, folder, branch))}
              />
            ) : null}
          </Reveal>
        </YStack>
      ))}
      {missing.length > 0 ? (
        <PlainText px="$2" fontSize="$2" color="$textMuted">
          {`Cannot be opened now: ${missing.join(', ')}`}
        </PlainText>
      ) : null}
      <MoreOptions choice={choice} onChange={onChange} agent={agent} listed={folders} onAdd={add} />
    </YStack>
  );
}

type MoreOptionsProps = ChoiceProps & {
  readonly agent: Answer<AgentProvider>;
  readonly listed: readonly string[];
  readonly onAdd: (folder: string) => void;
};

function MoreOptions({ choice, onChange, agent, listed, onAdd }: MoreOptionsProps) {
  const { model, effort = '' } = choice;
  const [open, setOpen] = useState(model !== '' || effort !== '');
  const efforts = effortsFor(agent, model);
  if (!open) {
    return (
      <Button look="outline" self="flex-start" icon={Plus} onPress={() => setOpen(true)}>
        {efforts.length > 0 ? 'Another folder, model or effort' : 'Another folder or model'}
      </Button>
    );
  }
  return (
    <FadeIn>
      <YStack gap="$3" p="$2">
        <FolderFinder
          nodeId={agent.nodeId}
          roots={agent.directories}
          listed={listed}
          onAdd={onAdd}
        />
        <ModelChoice
          key={agent.name}
          models={agent.models ?? []}
          model={model}
          onChange={(chosen) => onChange({ ...choice, model: chosen })}
        />
        <EffortChoice
          efforts={efforts}
          effort={effort}
          inGap="$3"
          onChange={(chosen) => onChange({ ...choice, effort: chosen })}
        />
      </YStack>
    </FadeIn>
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
        <ComputerMark id={node.id} os={node.os} />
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
      <Checkbox
        label={node.displayName}
        explanation={agents.map(({ name }) => providerName(name)).join(', ')}
        value={choice !== undefined}
        onChange={(wanted) => onChange(wanted ? firstChoice(option) : undefined)}
      >
        <ComputerMark id={node.id} os={node.os} />
      </Checkbox>
      <Reveal open={choice !== undefined && agent !== undefined} inGap="$2">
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
            <LimitsHere nodeId={node.id} provider={agent.name} />
            <FolderChoice agent={agent} recent={recent} choice={choice} onChange={onChange} />
          </YStack>
        ) : null}
      </Reveal>
    </Card>
  );
}
