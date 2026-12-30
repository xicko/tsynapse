import { createContext } from 'react';

type ArtifactsOfPage = {
  readonly count: number;
  readonly toReview: number;
  readonly isShown: boolean;
  readonly show: (isShown: boolean) => void;
};

export const ArtifactsHere = createContext<ArtifactsOfPage | undefined>(undefined);
