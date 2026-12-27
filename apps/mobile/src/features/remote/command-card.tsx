import { t } from '@lingui/core/macro';
import { Button, IconButton, Problem, SmoothHeight, Swap, Text } from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import type { AdbResult, Device } from '@tsynapse/api';
import { CornerUpLeft, Radio, Square } from '@tamagui/lucide-icons';
import { Platform } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { PrintedText } from '@/components/printed-text';
import { CopyButton } from '@/features/devices/copy-button';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import type { CommandRun } from './commands';
import { ObstacleLine } from './obstacle-line';
import { explain, isObstacle, wayOutOf } from './obstacles';

const monospace = Platform.select({
  ios: 'Menlo',
  android: 'monospace',
  default: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace',
});

type OutputProps = { readonly result: AdbResult; readonly onLive: () => void };

function TimeIsOver({ onLive }: Pick<OutputProps, 'onLive'>) {
  return (
    <XStack items="center" justify="space-between" flexWrap="wrap" gap="$2">
      <Text role="status" fontSize="$2" color="$warningText">
        {t`Stopped after 30 seconds`}
      </Text>
      <Button height="$true" px="$3" icon={Radio} onPress={onLive}>
        {t`Run live`}
      </Button>
    </XStack>
  );
}

function Output({ result, onLive }: OutputProps) {
  const { output, exitCode, truncated, timedOut } = result;
  return (
    <YStack gap="$2">
      <PrintedText>{output}</PrintedText>
      {truncated ? (
        <Text fontSize="$2" color="$textMuted">
          {t`The output was too long. A part of it is left out.`}
        </Text>
      ) : null}
      {timedOut ? <TimeIsOver onLive={onLive} /> : null}
      {timedOut || exitCode === 0 ? null : <Problem lasts>{t`Exit code ${exitCode}`}</Problem>}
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
      <View flex={1}>
        <Waiting atOnce label={t`Running. You can leave this screen meanwhile.`} />
      </View>
      <Button aria-label={t`Stop command`} icon={Square} onPress={() => controller.abort()}>
        {t`Stop`}
      </Button>
    </XStack>
  );
}

function Failure({ run, device, onRepeat }: Pick<CommandCardProps, 'run' | 'device' | 'onRepeat'>) {
  const now = useNow();
  const { error, controller } = run;
  if (controller.signal.aborted) {
    return <ObstacleLine text={t`Stopped before it finished.`} wayOut={undefined} />;
  }
  const wayOut = wayOutOf(error, device, isObstacle(error) ? onRepeat : undefined);
  return <ObstacleLine text={explain(error, device, now)} wayOut={wayOut} />;
}

export function CommandCard({ run, device, onReuse, onRepeat, onLive }: CommandCardProps) {
  const { text, startedAt, status, result, error, controller } = run;
  const now = useNow();
  return (
    <YStack rounded="$3" borderWidth="$line.hairline" borderColor="$borderColor" bg="$surface">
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
              <CopyButton iconOnly label={t`Copy output`} text={result.output} />
            ) : null}
            <IconButton
              label={t`Use again: ${text}`}
              icon={CornerUpLeft}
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
