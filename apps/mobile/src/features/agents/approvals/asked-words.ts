import { t } from '@lingui/core/macro';
import type { AgentApproval } from '@tsynapse/api';

import { fold } from '@/components/plain-text';
import { isMissing } from '@/hub/is-missing';
import { useTellMissing } from '@/queries/missing-parts';
import { spanUntil, timeLeft } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { askingHelper } from '../helpers/helper-words';
import { providerName, workplaceName } from '../names';
import { useAskingWorker } from '../projects/project-queries';
import { useSession } from '../sessions/session-queries';
import { useComputers } from '../use-computers';

import { kindOf, previewOf, whatWaits } from './asked-kind';
import { outcomeInShort } from './decided';
import { keptAnswerOf } from './kept-answer';

const preview = { lines: 2, characters: 200 };

export function useAskedWords(approval: AgentApproval) {
  const query = useSession(approval.sessionId);
  const { data: session, error } = query;
  useTellMissing(query, t`names of agents`);
  const { nameOf } = useComputers();
  const worker = useAskingWorker(approval);
  const place = session
    ? [
        ...worker,
        ...(approval.helper ? [askingHelper(approval.helper)] : []),
        nameOf(session.nodeId),
        ...(worker.length > 0 ? [] : [workplaceName(session)]),
        providerName(session.provider),
      ].join(' · ')
    : isMissing(error)
      ? t`Unknown agent`
      : '…';
  const kind = kindOf(approval);
  const title = whatWaits(approval);
  const outcome = outcomeInShort(approval);
  const label = outcome
    ? `${outcome}, ${title}, ${place}`
    : approval.keptAnswer
      ? `${keptAnswerOf(approval).waitsForComputer}, ${title}, ${place}`
      : kind === 'permission'
        ? t`Review the request for ${title}, ${place}`
        : kind === 'question'
          ? t`Answer ${{ questions: title.toLowerCase() }}, ${place}`
          : t`Read ${{ plan: title.toLowerCase() }}, ${place}`;
  const now = useNow();
  const asked = fold(previewOf(approval), preview).shown;
  const left = timeLeft(approval.expiresAt, now)
    ? t`${{ time: spanUntil(approval.expiresAt, now) }} left`
    : t`Time is up`;
  return { computer: session && nameOf(session.nodeId), place, kind, title, label, asked, left };
}
