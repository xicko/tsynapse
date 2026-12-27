import { t } from '@lingui/core/macro';
import { useArtifacts } from './artifact-queries';
import { ArtifactRows } from './artifact-rows';

const empty = {
  title: t`Nothing yet`,
  message: t`Pages, documents, pictures and files that the agent makes for you are here.`,
};

type ArtifactListProps = {
  readonly sessionId: string;
  readonly toReview: number;
  readonly onShowInChat: (sequence: number) => void;
};

export function ArtifactList({ sessionId, toReview, onShowInChat }: ArtifactListProps) {
  return (
    <ArtifactRows
      query={useArtifacts(sessionId)}
      loading={t`Loading what the agent made…`}
      failed={t`Could not load what the agent made`}
      empty={empty}
      toReview={toReview}
      isMarked
      within={{ sessionId }}
      onShowInChat={({ sequence }) => onShowInChat(sequence)}
    />
  );
}
