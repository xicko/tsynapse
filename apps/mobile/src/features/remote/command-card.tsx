import { Button, SmoothHeight, Swap } from '@tsynapse/ui';
import type { AdbResult, Device } from '@tsynapse/api';
import { CornerUpLeft, Radio, Square } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { Platform } from 'react-native';
import { Spinner, Text, XStack, YStack } from 'tamagui';

import { CopyButton } from '@/features/devices/copy-button';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import type { CommandRun } from './commands';
import { ObstacleLine } from './obstacle-line';
import { explain, isObstacle, wayOutOf } from './obstacles';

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

type OutputProps = { readonly result: AdbResult; readonly onLive: () => void };

function TimeIsOver({ onLive }: Pick<OutputProps, 'onLive'>) {
  return (
    <XStack items="center" justify="space-between" flexWrap="wrap" gap="$2">
      <Text role="status" fontSize="$2" color="$warningText">
        Stopped after 30 seconds
      </Text>
      <Button height={44} px="$3" icon={Radio} onPress={onLive}>
        Run live
      </Button>
    </XStack>
  );
}

function Output({ result, onLive }: OutputProps) {
  const [length, setLength] = useState(firstLength);
  const { output, exitCode, truncated, timedOut } = result;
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
          The output was too long. A part of it is left out.
        </Text>
      ) : null}
      {timedOut ? <TimeIsOver onLive={onLive} /> : null}
      {timedOut || exitCode === 0 ? null : (
        <Text fontSize="$2" color="$dangerText">
          {`Exit code ${exitCode}`}
        </Text>
      )}
    </YStack>
  );
}

type CommandCardProps = {
  readonly run: CommandRun;
  readonly device: Device;
  readonly onReuse: (text: string) => void;
  readonly onRepeat: () => void;
  readonly onLive: () => void;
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

function Failure({ run, device, onRepeat }: Pick<CommandCardProps, 'run' | 'device' | 'onRepeat'>) {
  const now = useNow();
  const { error, controller } = run;
  if (controller.signal.aborted) {
    return <ObstacleLine text="Stopped before it finished." wayOut={undefined} />;
  }
  const wayOut = wayOutOf(error, device, isObstacle(error) ? onRepeat : undefined);
  return <ObstacleLine text={explain(error, device, now)} wayOut={wayOut} />;
}

export function CommandCard({ run, device, onReuse, onRepeat, onLive }: CommandCardProps) {
  const { text, startedAt, status, result, error, controller } = run;
  const now = useNow();
  return (
    <YStack rounded="$3" borderWidth={1} borderColor="$borderColor" bg="$surface">
      <SmoothHeight>
        <YStack p="$3" gap="$2">
          <XStack items="center" gap="$2">
            <YStack flex={1}>
              <Text fontSize="$1" color="$textMuted">
                {clockTime(startedAt, now)}
              </Text>
              <Text fontSize="$2" fontWeight="600" select="text" style={{ fontFamily: monospace }}>
                {text}
              </Text>
            </YStack>
            {result?.output ? (
              <CopyButton iconOnly label="Copy output" text={result.output} />
            ) : null}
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
          <Swap at={status}>
            {status === 'pending' ? <Running controller={controller} /> : null}
            {result ? <Output result={result} onLive={onLive} /> : null}
            {error ? <Failure run={run} device={device} onRepeat={onRepeat} /> : null}
          </Swap>
        </YStack>
      </SmoothHeight>
    </YStack>
  );
}
