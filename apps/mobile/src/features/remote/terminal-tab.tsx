import type { Device } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { useRef, useState } from 'react';
import { Platform, ScrollView, type ScrollViewInstance } from 'react-native';
import { KeyboardAvoidingView } from 'react-native-keyboard-controller';
import { YStack } from 'tamagui';

import { Problem } from '@/features/devices/problem';

import { CommandCard } from './command-card';
import { CommandField } from './command-field';
import { isLive, riskOf } from './command-kinds';
import { CommandSuggestions } from './command-suggestions';
import { useCommands, type CommandRun } from './commands';
import { EmptyTerminal } from './empty-terminal';
import { useStartLiveView } from './live-view';
import { LiveViews } from './live-views';
import { parseCommand, straightenQuotes } from './parse-command';
import { useRemoteStore } from './remote-store';

const maxWidth = 1000;

function progressOf(runs: readonly CommandRun[]): string {
  return runs.map(({ id, status }) => `${id}${status}`).join();
}

type TerminalTabProps = {
  readonly device: Device;
  readonly draft: string;
  readonly onDraft: (text: string) => void;
};

export function TerminalTab({ device, draft, onDraft }: TerminalTabProps) {
  const { runs, run, clear } = useCommands(device.id);
  const { start, starting } = useStartLiveView(device);
  const rememberCommand = useRemoteStore((state) => state.rememberCommand);
  const [problem, setProblem] = useState<string>();
  const transcript = useRef<ScrollViewInstance>(null);
  const followed = useRef('');
  const settled = runs.some(({ status }) => status !== 'pending');

  const edit = (text: string) => {
    onDraft(text);
    setProblem(undefined);
  };

  const send = async (text: string, words: readonly string[]) => {
    const risk = riskOf(words, device.displayName);
    if (risk && !(await confirm({ ...risk, destroys: true }))) return;
    edit('');
    rememberCommand(text, device.id);
    if (isLive(words)) start(words, () => run(text, words));
    else run(text, words);
  };

  const submit = () => {
    const text = (Platform.OS === 'ios' ? straightenQuotes(draft) : draft).trim();
    if (text === '') return;
    const parsed = parseCommand(text);
    if (parsed.words === undefined) setProblem(parsed.problem);
    else void send(text, parsed.words);
  };

  const followNewest = () => {
    const progress = progressOf(runs);
    if (followed.current === progress) return;
    followed.current = progress;
    transcript.current?.scrollToEnd({ animated: false });
  };

  return (
    <KeyboardAvoidingView behavior="padding" automaticOffset style={{ flex: 1 }}>
      <YStack flex={1} width="100%" maxW={maxWidth} self="center" px="$3" pb="$3" gap="$3">
        <LiveViews deviceId={device.id} />
        <ScrollView
          ref={transcript}
          onContentSizeChange={followNewest}
          keyboardShouldPersistTaps="handled"
          contentContainerStyle={{
            flexGrow: 1,
            justifyContent: 'flex-end',
            gap: 10,
            paddingTop: 12,
          }}
        >
          {runs.map((shown) => (
            <CommandCard
              key={shown.id}
              run={shown}
              device={device}
              onReuse={edit}
              onRepeat={() => run(shown.text, shown.words)}
              onLive={() => start(shown.words)}
            />
          ))}
          {runs.length > 0 ? null : (
            <EmptyTerminal starting={starting} onPick={edit} onLive={(words) => start(words)} />
          )}
        </ScrollView>
        <Problem message={problem} />
        <CommandSuggestions deviceId={device.id} typed={draft} onPick={edit} />
        <CommandField
          deviceId={device.id}
          draft={draft}
          invalid={problem !== undefined}
          sending={starting}
          onDraft={edit}
          onSubmit={submit}
          onClear={settled ? clear : undefined}
        />
      </YStack>
    </KeyboardAvoidingView>
  );
}
