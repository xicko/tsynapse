import { t } from '@lingui/core/macro';
import type { ReactNode } from 'react';
import { Spinner, View, YStack } from 'tamagui';

import { Button } from '../../components/button';
import { FadeIn } from '../../components/fade-in';
import { readAsOne } from '../../components/pressable';
import { Problem } from '../../components/problem';
import { Text } from '../../components/text';

const shortWait = 200;

type ProblemWithRetryProps = {
  readonly problem: string | undefined;
  readonly onRetry: (() => void) | undefined;
};

function Beside({ children }: { readonly children: ReactNode }) {
  return (
    <YStack items="center" justify="center" gap="$3" p="$4" minH="$10">
      {children}
    </YStack>
  );
}

export function ProblemWithRetry({ problem, onRetry }: ProblemWithRetryProps) {
  return (
    <Beside>
      <Problem text="center">{problem}</Problem>
      {onRetry ? <Button onPress={onRetry}>{t`Retry`}</Button> : null}
    </Beside>
  );
}

type InsteadOfRowsProps = ProblemWithRetryProps & {
  readonly busy: boolean;
  readonly empty: string;
};

export function InsteadOfRows({ busy, problem, empty, onRetry }: InsteadOfRowsProps) {
  if (busy) {
    return (
      <Beside>
        <View {...readAsOne} role="status" aria-label={t`Loading`}>
          <FadeIn after={shortWait}>
            <Spinner aria-hidden size="small" color="$textMuted" />
          </FadeIn>
        </View>
      </Beside>
    );
  }
  if (problem) return <ProblemWithRetry problem={problem} onRetry={onRetry} />;
  return (
    <Beside>
      <Text text="center" color="$textMuted">
        {empty}
      </Text>
    </Beside>
  );
}
