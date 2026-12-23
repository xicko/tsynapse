import type { X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { Text, View } from 'tamagui';

import { BarButton } from './bar-button';
import { TabLabel } from './tab-label';

const mostShown = 9;
const largestBadgeScale = 1.4;

function Badge({ count }: { readonly count: number }) {
  return (
    <View
      position="absolute"
      t={-6}
      l={14}
      minW={18}
      minH={18}
      px={4}
      rounded={9}
      items="center"
      justify="center"
      bg="$danger"
    >
      <Text fontSize={11} maxFontSizeMultiplier={largestBadgeScale} fontWeight="700" color="$white">
        {count > mostShown ? `${mostShown}+` : count}
      </Text>
    </View>
  );
}

function Dot() {
  return (
    <View
      testID="problem-dot"
      position="absolute"
      t={-2}
      r={-3}
      width={9}
      height={9}
      rounded={5}
      bg="$dangerText"
    />
  );
}

type PlaceFaceProps = {
  readonly title: string;
  readonly icon: typeof X;
  readonly active: boolean;
  readonly mark?: ReactNode;
};

function PlaceFace({ title, icon: Icon, active, mark }: PlaceFaceProps) {
  return (
    <>
      <View>
        <Icon
          size={24}
          strokeWidth={active ? 2 : 1.5}
          color={active ? '$accentText' : '$textMuted'}
        />
        {mark}
      </View>
      <TabLabel title={title} active={active} />
    </>
  );
}

export type Notice = { readonly text: string; readonly count?: number };

type BarPlaceProps = {
  readonly title: string;
  readonly icon: typeof X;
  readonly width: number;
  readonly active: boolean;
  readonly notice?: Notice | undefined;
  readonly onPress: () => void;
};

function markOf(notice: Notice | undefined) {
  if (!notice) return null;
  return notice.count === undefined ? <Dot /> : <Badge count={notice.count} />;
}

export function TabItem({ title, icon, width, active, notice, onPress }: BarPlaceProps) {
  return (
    <BarButton
      role="tab"
      width={width}
      aria-label={[title, notice?.text].filter(Boolean).join(', ')}
      aria-selected={active}
      onPress={onPress}
    >
      <PlaceFace title={title} icon={icon} active={active} mark={markOf(notice)} />
    </BarButton>
  );
}

export function MoreItem({ title, icon, width, active, notice, onPress }: BarPlaceProps) {
  const state = [active ? `${title} is open` : undefined, notice?.text].filter(Boolean);
  return (
    <BarButton
      role="button"
      width={width}
      aria-label={['More', ...state].join(', ')}
      aria-haspopup="dialog"
      onPress={onPress}
    >
      <PlaceFace title={title} icon={icon} active={active} mark={markOf(notice)} />
    </BarButton>
  );
}
