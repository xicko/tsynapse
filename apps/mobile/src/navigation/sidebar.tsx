import { t } from '@lingui/core/macro';
import { PanelLeftClose, PanelLeftOpen, Search } from '@tamagui/lucide-icons';
import { motion, scale, settleCurve, StatusDot } from '@tsynapse/ui';
import { Line } from '@tsynapse/ui/show/line';
import { usePathname } from 'expo-router';
import { Platform, ScrollView } from 'react-native';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, YStack } from 'tamagui';

import { useHubMissing } from '@/events/connection-watch';
import { useEventsStatus } from '@/events/use-events-status';
import { pageKeyLabel } from '@/keyboard/page-keys';
import { shortcutLabel, useShortcut } from '@/keyboard/use-shortcut';
import { hasPalette, usePaletteStore } from '@/palette/palette-store';
import { openSheet } from '@/sheets/open-sheet';

import { railWidth, useLayoutStore, useSidebar } from './layout-store';
import { goTo, ownPages, placeOf, type PlaceName } from './places';
import { SidebarRow } from './sidebar-row';
import { dailyTabs, otherTabs, type TabName } from './tabs';
import { useLive } from './use-live';
import { useMoving } from './use-moving';
import { useNotices } from './use-notices';

const slides = Platform.OS === 'web';

function ConnectionRow({ open }: { readonly open: boolean }) {
  const connected = useEventsStatus() === 'open';
  const missing = useHubMissing();
  const title = connected ? t`Connected` : missing ? t`No connection` : t`Connecting…`;
  return (
    <SidebarRow
      role="button"
      title={title}
      icon={<StatusDot tone={connected ? 'success' : missing ? 'danger' : 'neutral'} />}
      open={open}
      onPress={() => void openSheet('connection-sheet')}
    />
  );
}

function Pages() {
  const insets = useSafeAreaInsets();
  const pathname = usePathname();
  const { canOpen, open } = useSidebar();
  const toggle = useLayoutStore((state) => state.toggleSidebar);
  const search = usePaletteStore((state) => state.show);
  useShortcut('b', toggle, { enabled: canOpen });
  const notices = useNotices();
  const live = useLive();
  const current = placeOf(pathname);

  const row = (place: {
    readonly name: PlaceName;
    readonly title: string;
    readonly icon: typeof PanelLeftOpen;
  }) => (
    <SidebarRow
      key={place.name}
      title={place.title}
      icon={place.icon}
      open={open}
      current={place.name === current}
      notice={notices[place.name as TabName]}
      live={live[place.name]}
      hint={open ? undefined : pageKeyLabel(place.name)}
      onPress={() => goTo(place.name, pathname)}
    />
  );

  return (
    <YStack
      role="navigation"
      aria-label={t`Pages`}
      flex={1}
      width="100%"
      minW={railWidth}
      pt={insets.top + scale.space[2]}
      pb={insets.bottom + scale.space[2]}
      pl={insets.left}
      bg="$surface"
      borderRightWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <ScrollView
        style={{ flex: 1 }}
        contentContainerStyle={{ gap: scale.space['0.5'], overflow: 'hidden' }}
      >
        {hasPalette ? (
          <SidebarRow
            role="button"
            title={t`Search`}
            icon={Search}
            open={open}
            hint={shortcutLabel('k')}
            onPress={search}
          />
        ) : null}
        {dailyTabs.map(row)}
        <View my="$2" mx="$4">
          <Line />
        </View>
        {otherTabs.map(row)}
      </ScrollView>
      <View gap="$0.5" pt="$2">
        {ownPages.map(row)}
        <ConnectionRow open={open} />
        {canOpen ? (
          <SidebarRow
            role="button"
            title={open ? t`Collapse` : t`Show names`}
            icon={open ? PanelLeftClose : PanelLeftOpen}
            open={open}
            hint={shortcutLabel('b')}
            onPress={toggle}
          />
        ) : null}
      </View>
    </YStack>
  );
}

export function Sidebar({ shown }: { readonly shown: boolean }) {
  const insets = useSafeAreaInsets();
  const { width } = useSidebar();
  const duration = useReducedMotion() ? 0 : motion.standard;
  const isDrawn = useMoving(shown, duration) || shown;
  if (!shown && !slides) return null;
  return (
    <Animated.View
      testID={isDrawn ? 'sidebar' : undefined}
      aria-hidden={!shown}
      style={{
        width: shown ? width + insets.left : 0,
        alignItems: 'flex-end',
        overflow: 'hidden',
        transitionProperty: 'width',
        transitionDuration: duration,
        transitionTimingFunction: settleCurve,
      }}
    >
      {isDrawn ? <Pages /> : null}
    </Animated.View>
  );
}
