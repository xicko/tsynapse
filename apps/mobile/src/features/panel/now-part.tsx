import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { Plus } from '@tamagui/lucide-icons';
import { Button, Group, Section } from '@tsynapse/ui';
import { ScrollView, Text, XStack, YStack } from 'tamagui';

import type { DesktopShell } from '@/desktop/desktop-shell';
import { ApprovalCard } from '@/features/agents/approvals/approval-card';
import { useWaitingApprovals } from '@/features/agents/approvals/approval-queries';
import { useRunningSessions } from '@/features/agents/overview/overview-queries';
import { SessionLine } from '@/features/agents/projects/project-session-row';
import { QueryView } from '@/queries/query-view';
import { together } from '@/queries/together';

type WaitingProps = { readonly waiting: readonly AgentApproval[] };

function Requests({ waiting }: WaitingProps) {
  if (waiting.length === 0) return null;
  return (
    <Section label="Needs your answer">
      <YStack gap="$2">
        {waiting.map((approval) => (
          <ApprovalCard key={approval.id} approval={approval} />
        ))}
      </YStack>
    </Section>
  );
}

type AtWorkProps = WaitingProps & { readonly running: readonly AgentSession[] };

function AtWork({ running, waiting }: AtWorkProps) {
  const isAbove = ({ id }: AgentSession) => waiting.some(({ sessionId }) => sessionId === id);
  const others = running.filter((session) => !isAbove(session));
  if (others.length === 0 && waiting.length > 0) return null;
  return (
    <Section label="Working now">
      {others.length > 0 ? (
        <Group>
          {others.map((session) => (
            <SessionLine key={session.id} session={session} namesProgram />
          ))}
        </Group>
      ) : (
        <Text px="$1" fontSize="$3" color="$textMuted">
          No agent works right now.
        </Text>
      )}
    </Section>
  );
}

export function NowPart({ shell }: { readonly shell: DesktopShell }) {
  const waiting = useWaitingApprovals();
  const running = useRunningSessions();
  return (
    <YStack flex={1} minH={0}>
      <QueryView
        query={together({ waiting, running })}
        loading="Asking the hub…"
        failed="Could not load what goes on"
      >
        {(now) => (
          <ScrollView flex={1} minH={0}>
            <YStack p="$3" gap="$4">
              <Requests waiting={now.waiting} />
              <AtWork {...now} />
            </YStack>
          </ScrollView>
        )}
      </QueryView>
      <XStack shrink={0} gap="$2" p="$2" borderTopWidth="$line.hairline" borderColor="$borderColor">
        <Button flex={1} icon={Plus} onPress={() => void shell.openFromPanel('start agent')}>
          New agent
        </Button>
        <Button look="outline" onPress={() => void shell.openFromPanel('page agents')}>
          Open tsynapse
        </Button>
      </XStack>
    </YStack>
  );
}
