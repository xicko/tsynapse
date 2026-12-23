import { Button } from '@tsynapse/ui';
import type { AdbResult } from '@tsynapse/api';
import { CornerUpLeft, Square } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { Platform } from 'react-native';
import { Spinner, Text, XStack, YStack } from 'tamagui';

import { CopyButton } from '@/features/devices/copy-button';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import type { CommandRun } from './commands';

const firstLength = 4_000;
const growth = 5;
const longestLine = 500;
const monospace = Platform.select({
  ios: 'Menlo',
  android: 'monospace',
  default: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace',
});

function startOfTail(output: string, length: number): number {
  const cut = output.length - length;
  if (cut <= 0) return 0;
  const lineEnd = output.slice(cut, cut + longestLine).indexOf('\n');
  return lineEnd === -1 ? cut : cut + lineEnd + 1;
}

function Output({ result }: { readonly result: AdbResult }) {
  const [length, setLength] = useState(firstLength);
  const { output, exitCode, truncated } = result;
  const hidden = startOfTail(output, length);
  const shown = output.slice(hidden).trimEnd();
  return (
    <YStack gap="$2">
      {hidden > 0 ? (
        <Button self="flex-start" onPress={() => setLength(length * growth)}>
          {`Show more (${hidden.toLocaleString()} characters above)`}
        </Button>
      ) : null}
      <Text
        fontSize="$2"
        select="text"
        color={shown ? '$color' : '$textMuted'}
        style={{ fontFamily: monospace }}
      >
        {shown || 'No output'}
      </Text>
      {truncated ? (
        <Text fontSize="$2" color="$textMuted">
          The hub kept only the first part of this output.
        </Text>
      ) : null}
      {exitCode === 0 ? null : (
        <Text fontSize="$2" color="$dangerText">
          {`Exit code ${exitCode}`}
        </Text>
      )}
    </YStack>
  );
}

type CommandCardProps = {
  readonly run: CommandRun;
  readonly onReuse: (text: string) => void;
};

function Running({ controller }: Pick<CommandRun, 'controller'>) {
  return (
    <XStack items="center" gap="$3">
      <Spinner size="small" color="$color" />
      <Text flex={1} role="status" fontSize="$2" color="$textMuted">
        Running. You can leave this screen meanwhile.
      </Text>
      <Button aria-label="Stop command" icon={Square} onPress={() => controller.abort()}>
        Stop
      </Button>
    </XStack>
  );
}

export function CommandCard({ run, onReuse }: CommandCardProps) {
  const { text, startedAt, status, result, problem, controller } = run;
  const now = useNow();
  return (
    <YStack p="$3" gap="$2" rounded="$3" borderWidth={1} borderColor="$borderColor" bg="$surface">
      <XStack items="center" gap="$2">
        <YStack flex={1}>
          <Text fontSize="$1" color="$textMuted">
            {clockTime(startedAt, now)}
          </Text>
          <Text fontSize="$2" fontWeight="600" select="text" style={{ fontFamily: monospace }}>
            {text}
          </Text>
        </YStack>
        {result?.output ? <CopyButton iconOnly label="Copy output" text={result.output} /> : null}
        <Button
          look="ghost"
          width={44}
          height={44}
          p={0}
          icon={CornerUpLeft}
          aria-label={`Use again: ${text}`}
          onPress={() => onReuse(text)}
        />
      </XStack>
      {status === 'pending' ? <Running controller={controller} /> : null}
      {result ? <Output result={result} /> : null}
      {problem ? (
        <Text role="alert" fontSize="$2" color="$dangerText">
          {problem}
        </Text>
      ) : null}
    </YStack>
  );
}
