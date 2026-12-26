import { motion } from '@tsynapse/ui';
import { HeaderTitle } from 'expo-router/react-navigation';
import { useEffect, useState } from 'react';
import { Platform, useWindowDimensions } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { View } from 'tamagui';

import { ConnectionLine, useConnectionText } from '@/events/connection-line';
import { useHubMissing } from '@/events/connection-watch';
import { headerOptions } from '@/theme/app-theme';

import { useHasSidebar } from './layout-store';

const besideTheTitle = 128;
const leavesWithin = 2 * motion.standard;
const reachable = Platform.OS === 'web' ? {} : { accessible: true };

function ShowWhatToDo() {
  const text = useConnectionText();
  return (
    <View
      {...reachable}
      tag="button"
      role="button"
      aria-label={`${text}. Show what to do`}
      aria-live="polite"
      position="absolute"
      t={0}
      l={0}
      r={0}
      b={0}
      borderWidth={0}
      rounded="$3"
      bg="transparent"
      cursor="pointer"
      focusVisibleStyle={{
        outlineColor: '$outlineColor',
        outlineStyle: 'solid',
        outlineWidth: 2,
        outlineOffset: -2,
      }}
      onPress={() => void SheetManager.show('connection-sheet')}
    />
  );
}

export function ConnectionTitle({ children }: { readonly children: string }) {
  const missing = useHubMissing();
  const beside = useHasSidebar();
  const { width } = useWindowDimensions();
  return (
    <View
      flexDirection={beside ? 'row' : 'column'}
      items="center"
      justify="center"
      gap={beside ? '$3' : 0}
      minH={44}
      maxW={beside ? '100%' : width - besideTheTitle}
    >
      <HeaderTitle style={headerOptions.headerTitleStyle}>{children}</HeaderTitle>
      <ConnectionLine />
      {missing ? <ShowWhatToDo /> : null}
    </View>
  );
}

export const titleWithConnection = ({ children }: { readonly children: string }) => (
  <ConnectionTitle>{children}</ConnectionTitle>
);

export function useConnectionTitle() {
  const missing = useHubMissing();
  const [shown, setShown] = useState(missing);
  if (missing && !shown) setShown(true);

  useEffect(() => {
    if (missing) return undefined;
    const timer = setTimeout(() => setShown(false), leavesWithin);
    return () => clearTimeout(timer);
  }, [missing]);

  return shown ? { headerTitle: titleWithConnection } : {};
}
