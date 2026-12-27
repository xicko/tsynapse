import { releaseOfPage } from './release-of-page';

export const ownRelease = (): string | undefined => releaseOfPage(document);
