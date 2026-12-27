import { NeedsUpdate } from '@/components/needs-update';
import { isMissing } from '@/hub/is-missing';

import { openSession } from '../open-agent';

import { useToReview } from './artifact-queries';
import { ArtifactRows } from './artifact-rows';

const empty = {
  title: 'Nothing to review',
  message: 'Pages, documents, pictures and files from your agents are here until you open them.',
};

export function ReviewScreen() {
  const query = useToReview();
  if (isMissing(query.error)) return <NeedsUpdate />;
  return (
    <ArtifactRows
      query={query}
      loading="Loading what is to review…"
      failed="Could not load what is to review"
      empty={empty}
      toReview={query.data?.length ?? 0}
      onShowInChat={({ sessionId, sequence }) => openSession(sessionId, sequence)}
    />
  );
}
