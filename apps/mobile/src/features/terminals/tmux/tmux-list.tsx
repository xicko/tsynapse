import type { TmuxSession } from '@tsynapse/api';
import { Reveal } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';

import { TmuxRow } from './tmux-row';

type TmuxListProps = {
  readonly sessions: readonly TmuxSession[];
  readonly computer: string;
  readonly openingId: string | undefined;
  readonly onOpen: (session: TmuxSession) => void;
};

export function TmuxList({ sessions, computer, openingId, onOpen }: TmuxListProps) {
  return (
    <Reveal open={sessions.length > 0} follows>
      <YStack
        gap="$2"
        pt="$2"
        pb="$2"
        pl="$3"
        ml="$3"
        borderLeftWidth={1}
        borderColor="$borderColor"
      >
        <Text role="heading" fontSize="$2" fontWeight="600" color="$textMuted">
          {`In tmux on ${computer}`}
        </Text>
        {sessions.map((session) => (
          <TmuxRow
            key={session.id}
            session={session}
            computer={computer}
            busy={session.id === openingId}
            onOpen={() => onOpen(session)}
          />
        ))}
      </YStack>
    </Reveal>
  );
}
