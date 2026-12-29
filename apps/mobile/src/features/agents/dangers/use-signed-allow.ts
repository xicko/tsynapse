import { t } from '@lingui/core/macro';
import type { AgentApproval, Approvers } from '@tsynapse/api';

import { useApprovers } from '@/features/approvers/use-approvers';

import type { useDecide } from '../approvals/approval-queries';
import { ownerKey, refusals } from '../owner-key/owner-key-queries';

import { openStepGuard } from './step-guard-sheet';
import { useSignStep } from './step-queries';

type SignedAllow = {
  readonly allow: () => void;
  readonly isPending: boolean;
  readonly error: unknown;
  readonly refusal: string | undefined;
  readonly elsewhere: Approvers | undefined;
};

export function useSignedAllow(
  { id, dangers }: AgentApproval,
  nodeId: string,
  { mutate }: ReturnType<typeof useDecide>,
): SignedAllow | undefined {
  const { mutate: sign, data, isPending, error } = useSignStep(id);
  const approvers = useApprovers();
  if (!dangers?.length) return undefined;
  const phones: Approvers = {
    mayApprove: false,
    because: 'phone',
    items: approvers?.items ?? [],
    refusal: t`This step needs your fingerprint on an Android phone.`,
  };
  return {
    isPending,
    error,
    refusal: data && 'refusal' in data ? refusals[data.refusal] : undefined,
    elsewhere: ownerKey ? undefined : phones,
    allow: () =>
      sign(undefined, {
        onSuccess: (signed) => {
          if ('signature' in signed) mutate({ decision: 'allow', ...signed });
          else if (signed.refusal === 'unknown') openStepGuard(nodeId);
        },
      }),
  };
}
