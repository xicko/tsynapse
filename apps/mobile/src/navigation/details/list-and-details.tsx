import { EmptyState } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { View, XStack } from 'tamagui';

import { useHasDetails } from '../layout-store';
import { useArrowsInList } from './arrows-in-list';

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
  const pane = useArrowsInList(hasDetails, shown);
  return (
    <XStack flex={1} bg="$background">
      <View
        {...pane}
        {...(hasDetails ? { width: width >= roomyFrom ? roomyListWidth : listWidth } : { flex: 1 })}
      >
        {children}
      </View>
      {hasDetails ? (
        <View flex={1} minW={0} borderLeftWidth={1} borderColor="$borderColor">
          {shown ? (
            <View key={shown} flex={1}>
              {details(shown)}
            </View>
          ) : (
            <EmptyState title={nothing.title} message={nothing.message} />
          )}
        </View>
      ) : null}
    </XStack>
  );
}
