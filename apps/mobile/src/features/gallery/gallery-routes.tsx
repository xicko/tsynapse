import { LoadingState } from '@tsynapse/ui';
import { lazy, Suspense, type ComponentType } from 'react';

import type * as gallery from './gallery';

type Gallery = typeof gallery;

function fromGallery(screenOf: (screens: Gallery) => ComponentType) {
  const Screen = lazy(async () => ({ default: screenOf(await import('./gallery')) }));
  return function GalleryRoute() {
    return (
      <Suspense fallback={<LoadingState message="Loading components…" />}>
        <Screen />
      </Suspense>
    );
  };
}

export const ComponentsRoute = fromGallery(({ ComponentsScreen }) => ComponentsScreen);
export const CategoryRoute = fromGallery(({ CategoryScreen }) => CategoryScreen);
