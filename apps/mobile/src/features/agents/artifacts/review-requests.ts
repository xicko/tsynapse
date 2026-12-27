import type { ReviewArtifactsInputBody } from '@tsynapse/api';

const mostInOne = 200;

export function reviewRequests(
  chosen: ReviewArtifactsInputBody,
): readonly ReviewArtifactsInputBody[] {
  const { ids = [] } = chosen;
  if (ids.length <= mostInOne) return [chosen];
  return Array.from({ length: Math.ceil(ids.length / mostInOne) }, (_, index) => ({
    ids: ids.slice(index * mostInOne, (index + 1) * mostInOne),
  }));
}
