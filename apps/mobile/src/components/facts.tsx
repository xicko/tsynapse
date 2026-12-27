import { Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';

type FactProps = {
  readonly label: string;
  readonly children: string | undefined;
  readonly code?: boolean;
};

export function Fact({ label, children, code = false }: FactProps) {
  if (!children) return null;
  return (
    <XStack gap="$3" items="flex-start">
      <Text width="$11" shrink={0} fontSize="$2" lineHeight="$4" color="$textMuted">
        {label}
      </Text>
      <PlainText flex={1} minW={0} code={code} fontSize={code ? '$2' : '$4'} lineHeight="$4">
        {children}
      </PlainText>
    </XStack>
  );
}

export function Facts({ children }: { readonly children: ReactNode }) {
  return <YStack gap="$1">{children}</YStack>;
}
