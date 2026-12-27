import { t } from '@lingui/core/macro';
import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { Plus } from '@tamagui/lucide-icons';
import { Button, Group, Row, Section } from '@tsynapse/ui';
import { ScrollView, XStack, YStack } from 'tamagui';

import type { DesktopShell } from '@/desktop/desktop-shell';
import { ApprovalCard } from '@/features/agents/approvals/approval-card';
import { useWaitingApprovals } from '@/features/agents/approvals/approval-queries';
import { useKnownAccounts } from '@/features/agents/accounts/account-queries';
import { useRunningSessions } from '@/features/agents/overview/overview-queries';
import { SessionLine } from '@/features/agents/projects/project-session-row';
import { useDevices } from '@/features/devices/devices-queries';
import { useChatPlaces } from '@/features/notes/chat-places';
import { QueryView } from '@/queries/query-view';
import { together } from '@/queries/together';
import { useNow } from '@/time/use-now';

import { LimitsAndDevices } from './limits-and-devices';
import { MessagesPart } from './messages-part';
import { QuietLine } from './quiet-line';

type WaitingProps = { readonly waiting: readonly AgentApproval[] };

function Requests({ waiting }: WaitingProps) {
  if (waiting.length === 0) return null;
  return (
    <Section label={t`Needs your answer`}>
      <YStack gap="$2">
        {waiting.map((approval) => (
          <ApprovalCard key={approval.id} approval={approval} />
        ))}
      </YStack>
    </Section>
  );
}

const mostAtWork = 5;

type AtWorkProps = WaitingProps & {
  readonly running: readonly AgentSession[];
  readonly showAll: () => void;
};

function AtWork({ running, waiting, showAll }: AtWorkProps) {
  const isAbove = ({ id }: AgentSession) => waiting.some(({ sessionId }) => sessionId === id);
  const others = running.filter((session) => !isAbove(session));
  if (others.length === 0 && waiting.length > 0) return null;
  const shown = others.length > mostAtWork ? others.slice(0, mostAtWork - 1) : others;
  const left = others.length - shown.length;
  return (
    <Section label={t`Working now`}>
      {others.length > 0 ? (
        <Group>
          {shown.map((session) => (
            <SessionLine key={session.id} session={session} namesProgram />
          ))}
          {left > 0 ? (
            <Row title={t`${left} more are working`} icon="more" onPress={showAll} />
          ) : null}
        </Group>
      ) : (
        <QuietLine>{t`No agent works right now.`}</QuietLine>
      )}
    </Section>
  );
}

export function NowPart({ shell }: { readonly shell: DesktopShell }) {
  const waiting = useWaitingApprovals();
  const running = useRunningSessions();
  const now = useNow();
  const limits = useKnownAccounts(now);
  const devices = useDevices();
  const chats = useChatPlaces();
  const work = together({ waiting, running });
  const open = (page: string) => void shell.openFromPanel(page);
  return (
    <YStack flex={1} minH={0}>
      <QueryView
        query={{ ...work, data: chats.isFirstLoad ? undefined : work.data }}
        loading={t`Asking the hub…`}
        failed={t`Could not load what happens now`}
      >
        {(shown) => (
          <ScrollView flex={1} minH={0}>
            <YStack p="$3" gap="$4">
              <Requests waiting={shown.waiting} />
              <MessagesPart chats={chats} now={now} />
              <AtWork {...shown} showAll={() => open('page agents')} />
              <LimitsAndDevices
                limits={limits}
                devices={devices}
                now={now}
                showDevices={() => open('page devices')}
              />
            </YStack>
          </ScrollView>
        )}
      </QueryView>
      <XStack shrink={0} gap="$2" p="$2" borderTopWidth="$line.hairline" borderColor="$borderColor">
        <Button flex={1} icon={Plus} onPress={() => open('start agent')}>{t`New agent`}</Button>
        <Button look="outline" onPress={() => open('page agents')}>{t`Open tsynapse`}</Button>
      </XStack>
    </YStack>
  );
}
