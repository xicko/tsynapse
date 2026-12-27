import { t } from '@lingui/core/macro';
import { Reveal, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import type { SeenTmuxSession } from './tmux-queries';
import { TmuxRow } from './tmux-row';
import { notAnswering } from './tmux-text';

type TmuxListProps = {
  readonly sessions: readonly SeenTmuxSession[];
  readonly computer: string;
  readonly openingId: string | undefined;
  readonly onOpen: (session: SeenTmuxSession) => void;
};

export function TmuxList({ sessions, computer, openingId, onOpen }: TmuxListProps) {
  const isSilent = sessions.some((session) => session.isSilent);
  return (
    <Reveal open={sessions.length > 0} follows>
      <YStack
        gap="$2"
        pt="$2"
        pb="$2"
        pl="$3"
        ml="$3"
        borderLeftWidth="$line.hairline"
        borderColor="$borderColor"
      >
        <Text role="heading" fontSize="$2" fontWeight="600" color="$textMuted">
          {[t`In tmux on ${computer}`, isSilent ? notAnswering : ''].filter(Boolean).join(' · ')}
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
