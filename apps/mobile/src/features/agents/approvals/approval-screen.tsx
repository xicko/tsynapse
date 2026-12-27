import { t } from '@lingui/core/macro';
import type { AgentApproval } from '@tsynapse/api';
import { useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

import { BesideList } from '@/navigation/details/beside-list';
import { QueryView } from '@/queries/query-view';

import { useSession } from '../sessions/session-queries';

import { useApproval } from './approval-queries';
import { kindOf } from './asked-kind';
import { PermissionRequest } from './permission-request';
import { PlanRequest } from './plan-request';
import { QuestionRequest } from './question-request';

const pages = {
  permission: PermissionRequest,
  question: QuestionRequest,
  plan: PlanRequest,
} as const;

function LoadedApproval({ approval }: { readonly approval: AgentApproval }) {
  const Page = pages[kindOf(approval)];
  return (
    <QueryView
      query={useSession(approval.sessionId)}
      loading={t`Loading where it asks…`}
      failed={t`Could not load the session`}
    >
      {(session) => <Page approval={approval} session={session} />}
    </QueryView>
  );
}

export function ApprovalPage({ approvalId }: { readonly approvalId: string }) {
  return (
    <View flex={1} bg="$background">
      <QueryView
        key={approvalId}
        query={useApproval(approvalId)}
        loading={t`Loading the request…`}
        failed={t`Could not load the request`}
      >
        {(approval) => <LoadedApproval approval={approval} />}
      </QueryView>
    </View>
  );
}

export function ApprovalScreen() {
  const { approvalId } = useLocalSearchParams<{ approvalId: string }>();
  return (
    <BesideList list="/agents" itemId={approvalId} as="request">
      <ApprovalPage approvalId={approvalId} />
    </BesideList>
  );
}
