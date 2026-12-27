import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { Plus } from '@tamagui/lucide-icons';
import { Button, Group, Section } from '@tsynapse/ui';
import { ScrollView, XStack, YStack } from 'tamagui';

import type { DesktopShell } from '@/desktop/desktop-shell';
import { ApprovalCard } from '@/features/agents/approvals/approval-card';
import { useWaitingApprovals } from '@/features/agents/approvals/approval-queries';
import { useKnownAccounts } from '@/features/agents/accounts/account-queries';
import { useRunningSessions } from '@/features/agents/overview/overview-queries';
import { SessionLine } from '@/features/agents/projects/project-session-row';
import { useDevices } from '@/features/devices/devices-queries';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';
import { together } from '@/queries/together';
import { useNow } from '@/time/use-now';

import { DevicesPart } from './devices-part';
import { LimitsPart } from './limits-part';
import { QuietLine } from './quiet-line';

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
        <QuietLine>No agent works right now.</QuietLine>
      )}
    </Section>
  );
}

export function NowPart({ shell }: { readonly shell: DesktopShell }) {
  const waiting = useWaitingApprovals();
  const running = useRunningSessions();
  const now = useNow();
  const accounts = useKnownAccounts(now);
  const devices = useDevices();
  useTellMissing(accounts, 'Limits');
  useTellMissing(devices, 'Devices');
  const open = (page: string) => void shell.openFromPanel(page);
  return (
    <YStack flex={1} minH={0}>
      <QueryView
        query={together({ waiting, running })}
        loading="Asking the hub…"
        failed="Could not load what goes on"
      >
        {(work) => (
          <ScrollView flex={1} minH={0}>
            <YStack p="$3" gap="$4">
              <Requests waiting={work.waiting} />
              <AtWork {...work} />
              {accounts.data?.items.length ? (
                <LimitsPart accounts={accounts.data.items} now={now} />
              ) : null}
              {devices.data && !accounts.isPending ? (
                <DevicesPart
                  devices={devices.data}
                  now={now}
                  showAll={() => open('page devices')}
                />
              ) : null}
            </YStack>
          </ScrollView>
        )}
      </QueryView>
      <XStack shrink={0} gap="$2" p="$2" borderTopWidth="$line.hairline" borderColor="$borderColor">
        <Button flex={1} icon={Plus} onPress={() => open('start agent')}>
          New agent
        </Button>
        <Button look="outline" onPress={() => open('page agents')}>
          Open tsynapse
        </Button>
      </XStack>
    </YStack>
  );
}
