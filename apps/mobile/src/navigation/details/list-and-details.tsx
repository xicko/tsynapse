import { EmptyState, Swap } from '@tsynapse/ui';
import { useDeferredValue, type ReactNode } from 'react';
import { View, XStack } from 'tamagui';

import { PaneWidth, useContentSize, useHasDetails } from '../layout-store';
import { useListKeys } from './list-keys';
import { PaneDivider } from './pane-divider';
import { useListWidth } from './use-list-width';

type ListAndDetailsProps = {
  readonly shown: string | undefined;
  readonly nothing: { readonly title: string; readonly message: string };
  readonly details: (itemId: string) => ReactNode;
  readonly children: ReactNode;
};

export function ListAndDetails({ shown, nothing, details, children }: ListAndDetailsProps) {
  const hasDetails = useHasDetails();
  const content = useContentSize();
  const panes = useListKeys(hasDetails, shown);
  const drawn = useDeferredValue(shown);
  const pane = useListWidth();
  return (
    <XStack flex={1} bg="$background">
      <View {...panes.list} {...(hasDetails ? { width: pane.width } : { flex: 1 })}>
        <PaneWidth value={hasDetails ? pane.width : undefined}>{children}</PaneWidth>
      </View>
      {hasDetails ? <PaneDivider {...pane} /> : null}
      {hasDetails ? (
        <View {...panes.details} flex={1} minW={0} borderLeftWidth={1} borderColor="$borderColor">
          <Swap quick at={shown && drawn ? drawn : ''} style={{ flex: 1 }}>
            {shown && drawn ? (
              <PaneWidth value={content.width - pane.width}>{details(drawn)}</PaneWidth>
            ) : (
              <EmptyState title={nothing.title} message={nothing.message} />
            )}
          </Swap>
        </View>
      ) : null}
    </XStack>
  );
}
