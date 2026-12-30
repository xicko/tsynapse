import { t } from '@lingui/core/macro';
import { focusRing, fullTarget, motion, reachable, scale, Spoken } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import { HeaderTitle } from 'expo-router/react-navigation';
import { useEffect, useState } from 'react';
import { useWindowDimensions } from 'react-native';
import { View } from 'tamagui';

import { ConnectionLine, useConnectionText } from '@/events/connection-line';
import { useHubMissing } from '@/events/connection-watch';
import { PageIsShown } from '@/events/shown-age';
import { useNews } from '@/events/use-news';
import { openSheet } from '@/sheets/open-sheet';
import { headerOptions } from '@/theme/app-theme';

import { useHasSidebar } from './layout-store';

const besideTheTitle = scale.size[12];
const leavesWithin = 2 * motion.standard;

function ShowWhatToDo() {
  const text = useConnectionText();
  const isNews = useNews('connection', 'away');
  return (
    <Spoken
      role="status"
      aria-live={isNews ? 'polite' : 'off'}
      position="absolute"
      t={0}
      l={0}
      r={0}
      b={0}
    >
      <View
        {...reachable}
        {...fullTarget}
        tag="button"
        role="button"
        aria-label={t`${text}. Show what to do`}
        flex={1}
        borderWidth={0}
        rounded="$3"
        bg="transparent"
        cursor="pointer"
        focusVisibleStyle={focusRing}
        onPress={() => void openSheet('connection-sheet')}
      />
    </Spoken>
  );
}

export function ConnectionNotice() {
  const missing = useHubMissing();
  return (
    <View shrink={1} maxW="100%">
      <ConnectionLine />
      {missing ? <ShowWhatToDo /> : null}
    </View>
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
      minH="$true"
      maxW={beside ? '100%' : width - besideTheTitle}
    >
      <HeaderTitle
        style={headerOptions.headerTitleStyle}
        allowFontScaling={headerOptions.headerTitleAllowFontScaling}
      >
        {children}
      </HeaderTitle>
      <ConnectionLine />
      {missing ? <ShowWhatToDo /> : null}
    </View>
  );
}

function TitleOfPage({ children }: { readonly children: string }) {
  return (
    <PageIsShown value={useIsFocused()}>
      <ConnectionTitle>{children}</ConnectionTitle>
    </PageIsShown>
  );
}

export const titleWithConnection = ({ children }: { readonly children: string }) => (
  <TitleOfPage>{children}</TitleOfPage>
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
