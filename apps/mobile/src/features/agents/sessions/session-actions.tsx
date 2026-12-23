import type { AgentSession } from '@tsynapse/api';
import { Bookmark, Trash2 } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Text, XStack, YStack } from 'tamagui';

import { leaveShown } from '@/navigation/details/leave-shown';
import { hasDetails } from '@/navigation/layout-store';

import { useSessionRemoval } from './use-session-removal';

function leavePage(): () => void {
  return hasDetails() ? leaveShown() : () => router.dismissTo('/agents');
}

export function SessionActions({ session }: { readonly session: AgentSession }) {
  const { possible, blocked, kept, toggleKept, changing, askAndRemove, removing } =
    useSessionRemoval(session);
  if (!possible) return null;
  return (
    <YStack gap="$2" pt="$2">
      <XStack gap="$2" flexWrap="wrap">
        <Button
          role="switch"
          aria-checked={kept}
          look={kept ? 'selected' : 'secondary'}
          icon={Bookmark}
          busy={changing}
          onPress={toggleKept}
        >
          Keep for ever
        </Button>
        <Button
          look="dangerSoft"
          icon={Trash2}
          busy={removing}
          disabled={blocked !== undefined}
          onPress={() => void askAndRemove(leavePage())}
        >
          Delete
        </Button>
      </XStack>
      {blocked ? (
        <Text fontSize="$2" color="$textMuted">
          {`${blocked} to delete the session.`}
        </Text>
      ) : null}
    </YStack>
  );
}
