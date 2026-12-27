import { ArrowRight } from '@tamagui/lucide-icons';
import { Button, Text } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { openSession } from './open-agent';

type SessionLinkProps = {
  readonly label: string;
  readonly sessionId: string;
  readonly sequence?: number;
};

export function SessionLink({ label, sessionId, sequence }: SessionLinkProps) {
  return (
    <Button
      look="ghost"
      height="auto"
      minH="$true"
      px="$2"
      justify="flex-start"
      onPress={() => openSession(sessionId, sequence)}
      aria-label={label}
    >
      <XStack flex={1} minW={0} items="center" gap="$2">
        <Text grow={1} shrink={1} flexBasis={0} minW={0} text="left" fontSize="$2" color="$color">
          {label}
        </Text>
        <ArrowRight size="$icon.standard" color="$textMuted" />
      </XStack>
    </Button>
  );
}
