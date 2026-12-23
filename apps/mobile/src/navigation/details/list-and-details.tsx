import { EmptyState } from '@tsynapse/ui';
import { useDeferredValue, type ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { View, XStack } from 'tamagui';

import { PaneWidth, useContentSize, useHasDetails } from '../layout-store';
import { useListKeys } from './list-keys';

const roomyFrom = 1600;
const listWidth = 380;
const roomyListWidth = 440;

type ListAndDetailsProps = {
  readonly shown: string | undefined;
  readonly nothing: { readonly title: string; readonly message: string };
  readonly details: (itemId: string) => ReactNode;
  readonly children: ReactNode;
};

export function ListAndDetails({ shown, nothing, details, children }: ListAndDetailsProps) {
  const { width } = useWindowDimensions();
  const hasDetails = useHasDetails();
  const content = useContentSize();
  const panes = useListKeys(hasDetails, shown);
  const drawn = useDeferredValue(shown);
  const listPane = width >= roomyFrom ? roomyListWidth : listWidth;
  return (
    <XStack flex={1} bg="$background">
      <View {...panes.list} {...(hasDetails ? { width: listPane } : { flex: 1 })}>
        <PaneWidth value={hasDetails ? listPane : undefined}>{children}</PaneWidth>
      </View>
      {hasDetails ? (
        <View {...panes.details} flex={1} minW={0} borderLeftWidth={1} borderColor="$borderColor">
          {shown && drawn ? (
            <PaneWidth value={content.width - listPane}>
              <View key={drawn} flex={1}>
                {details(drawn)}
              </View>
            </PaneWidth>
          ) : (
            <EmptyState title={nothing.title} message={nothing.message} />
          )}
        </View>
      ) : null}
    </XStack>
  );
}
