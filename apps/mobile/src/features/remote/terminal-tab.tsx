import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { confirm, Problem, scale, showToast } from '@tsynapse/ui';
import { useRef, useState } from 'react';
import { Platform, ScrollView, type ScrollViewInstance } from 'react-native';
import { YStack } from 'tamagui';

import { columnWidths } from '@/components/page-column';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';

import { CommandCard } from './command-card';
import { CommandField } from './command-field';
import { isLive, riskOf } from './command-kinds';
import { CommandSuggestions } from './command-suggestions';
import { useCommands, type CommandRun } from './commands';
import { EmptyTerminal } from './empty-terminal';
import { useStartLiveView } from './live-view';
import { LiveViews } from './live-views';
import { parseCommand, straightenQuotes } from './parse-command';
import { isLostBy } from './recent-commands';
import { useRemoteStore } from './remote-store';

function progressOf(runs: readonly CommandRun[]): string {
  return runs.map(({ id, status }) => `${id}${status}`).join();
}

export function TerminalTab({ device }: { readonly device: Device }) {
  const { runs, run, clear } = useCommands(device.id);
  const { start, starting } = useStartLiveView(device);
  const draft = useRemoteStore((state) => state.unsentCommand);
  const { rememberCommand, typeCommand } = useRemoteStore.getState();
  const [problem, setProblem] = useState<string>();
  const transcript = useRef<ScrollViewInstance>(null);
  const followed = useRef('');
  const settled = runs.some(({ status }) => status !== 'pending');

  const edit = (text: string) => {
    typeCommand(text);
    setProblem(undefined);
  };

  const pick = (text: string) => {
    const { commands, unsentCommand: typed } = useRemoteStore.getState();
    edit(text);
    if (!isLostBy(text, typed, commands)) return;
    showToast({
      title: t`Your command was replaced`,
      action: { label: t`Undo`, onPress: () => edit(typed) },
    });
  };

  const isAgreed = async (words: readonly string[]) => {
    const risk = riskOf(words, device.displayName);
    return !risk || confirm({ ...risk, because: 'lost' });
  };

  const repeat = async ({ text, words }: CommandRun) => {
    if (await isAgreed(words)) run(text, words);
  };

  const send = async (text: string, words: readonly string[]) => {
    if (!(await isAgreed(words))) return;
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
    <KeyboardFrame>
      <YStack flex={1} width="100%" maxW={columnWidths.list} self="center" px="$3" pb="$3" gap="$3">
        <LiveViews deviceId={device.id} />
        <ScrollView
          ref={transcript}
          onContentSizeChange={followNewest}
          keyboardShouldPersistTaps="handled"
          contentContainerStyle={{
            flexGrow: 1,
            justifyContent: 'flex-end',
            gap: scale.space['2.5'],
            paddingTop: scale.space[3],
          }}
        >
          {runs.map((shown) => (
            <CommandCard
              key={shown.id}
              run={shown}
              device={device}
              onReuse={pick}
              onRepeat={() => void repeat(shown)}
              onLive={() => start(shown.words)}
            />
          ))}
          {runs.length > 0 ? null : (
            <EmptyTerminal starting={starting} onPick={pick} onLive={(words) => start(words)} />
          )}
        </ScrollView>
        <Problem>{problem}</Problem>
        <CommandSuggestions deviceId={device.id} typed={draft} onPick={pick} />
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
    </KeyboardFrame>
  );
}
