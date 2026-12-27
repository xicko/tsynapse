import { t } from '@lingui/core/macro';
import { Stack } from 'expo-router';
import type { ReactNode } from 'react';

import { PanelHead } from '@/navigation/side-panel/panel-head';
import { usePanelPlace } from '@/navigation/side-panel/side-panel';

type PageHeadProps = {
  readonly title: string;
  readonly back: string;
  readonly onClose: () => void;
  readonly children?: ReactNode;
};

export function PageHead({ title, back, onClose, children }: PageHeadProps) {
  if (!usePanelPlace()) {
    return <Stack.Screen options={{ title, headerRight: () => children }} />;
  }
  return (
    <PanelHead title={title} what={t`the page`} back={back} onClose={onClose}>
      {children}
    </PanelHead>
  );
}
