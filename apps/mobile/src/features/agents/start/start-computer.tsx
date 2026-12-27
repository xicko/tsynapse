import type { AgentSession } from '@tsynapse/api';
import { Card, Reveal, SmoothHeight, Swap } from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { Text, XStack, YStack } from 'tamagui';

import { ComputerMark } from '@/features/devices/computer-mark';
import { useSleepers } from '@/features/devices/waking/use-sleepers';
import { useWakeThen, type Waking } from '@/features/devices/waking/use-wake-then';
import { WakeThenButton } from '@/features/devices/waking/wake-then-button';
import { WakingNote } from '@/features/devices/waking/waking-note';
import { useHub } from '@/hub/hub-session';

import { providerName } from '../names';
import { revealHidden } from '../text/plain-text';

import { choicesOf, firstChoice, type ComputerChoice } from './choices';
import { ComputerCard } from './computer-card';
import { useLastStartStore } from './last-start-store';
import { recentFolders } from './recent-folders';
import type { StartOption } from './start-options';

type StartComputerProps = {
  readonly option: StartOption;
  readonly sessions: readonly AgentSession[];
  readonly choice: ComputerChoice | undefined;
  readonly awaited: boolean;
  readonly here: boolean;
  readonly onChange: (choice: ComputerChoice | undefined) => void;
};

type OffProps = Pick<StartComputerProps, 'option' | 'choice' | 'onChange'> & {
  readonly state: string;
};

type LikeLastTimeProps = OffProps & {
  readonly last: ComputerChoice;
  readonly recent: readonly string[];
};

function worktreeOf({ branches }: ComputerChoice, folder: string) {
  const branch = branches?.[folder];
  return branch ? `In a new worktree from ${revealHidden(branch)}` : undefined;
}

function withOutlook(option: StartOption, outlook: string | undefined): StartOption {
  const { obstacle } = option;
  if (!obstacle || !outlook) return option;
  return { ...option, obstacle: { ...obstacle, help: `${obstacle.help} ${outlook}.` } };
}

function LikeLastTime({ option, state, last, recent, choice, onChange }: LikeLastTimeProps) {
  const { node } = option;
  const chosen = choice ?? last;
  const folders = [...new Set([...recent, ...chosen.directories])];
  const toggle = (folder: string) => {
    const { directories } = chosen;
    const isChosen = directories.includes(folder);
    onChange({
      ...chosen,
      directories: isChosen
        ? directories.filter((other) => other !== folder)
        : [...directories, folder],
    });
  };
  return (
    <Card p="$2" borderColor={choice ? '$infoBorder' : '$borderColor'}>
      <Checkbox
        label={node.displayName}
        explanation={state}
        value={choice !== undefined}
        onChange={(wanted) => onChange(wanted ? last : undefined)}
      >
        <ComputerMark id={node.id} os={node.os} />
      </Checkbox>
      <Reveal open={choice !== undefined} inGap="$2">
        <YStack pl="$4" gap="$2">
          <YStack role="group" aria-label="Folders">
            {folders.map((folder) => (
              <Checkbox
                key={folder}
                code
                label={revealHidden(folder)}
                explanation={worktreeOf(chosen, folder)}
                value={chosen.directories.includes(folder)}
                onChange={() => toggle(folder)}
              />
            ))}
          </YStack>
          <Text px="$2" fontSize="$2" color="$textMuted">
            {`${providerName(chosen.provider)}, as last time. Everything else can be chosen when it is on.`}
          </Text>
        </YStack>
      </Reveal>
    </Card>
  );
}

function NeverUsed({
  option,
  state,
  waking,
}: Omit<OffProps, 'choice' | 'onChange'> & { readonly waking: Waking }) {
  const { node } = option;
  return (
    <Card p="$3">
      <XStack gap="$3" items="center">
        <ComputerMark id={node.id} os={node.os} />
        <YStack flex={1} minW={0}>
          <Text fontWeight="600">{node.displayName}</Text>
          <Text fontSize="$2" color="$textMuted">
            {state}
          </Text>
        </YStack>
      </XStack>
      <WakeThenButton
        waking={waking}
        wake={`Wake ${node.displayName}`}
        join="Choose it when it is on"
      />
      <WakingNote waking={waking} />
    </Card>
  );
}

export function StartComputer(props: StartComputerProps) {
  const { option, sessions, choice, awaited, here, onChange } = props;
  const { id } = option.node;
  const { hubUrl } = useHub();
  const remembered = useLastStartStore(({ byHub }) => byHub[hubUrl]?.choices[id]);
  const outlook = useSleepers().outlookOf(id);
  const waking = useWakeThen({
    computers: [id],
    isReady: () => option.obstacle === undefined,
    about: id,
    here,
    then: 'Then you can choose its agent and folder.',
    go: () => onChange(firstChoice(option)),
  });
  const recent = recentFolders(sessions, id);
  const newest = sessions.find(({ nodeId, state }) => nodeId === id && state !== 'failed');
  const last = choice ?? remembered ?? (newest && choicesOf([newest])[id]);
  const state = ['Off', outlook].filter(Boolean).join('. ');
  const isOff = option.sleeps === true || awaited || waking.waiting;
  return (
    <SmoothHeight>
      <YStack gap="$2">
        <Swap at={isOff ? 'off' : 'on'}>
          {!isOff ? (
            <ComputerCard
              option={withOutlook(option, outlook)}
              recent={recent}
              choice={choice}
              onChange={onChange}
            />
          ) : last ? (
            <LikeLastTime
              option={option}
              state={state}
              last={last}
              recent={recent}
              choice={choice}
              onChange={onChange}
            />
          ) : (
            <NeverUsed option={option} state={state} waking={waking} />
          )}
        </Swap>
        {isOff ? null : <WakingNote waking={waking} />}
      </YStack>
    </SmoothHeight>
  );
}
