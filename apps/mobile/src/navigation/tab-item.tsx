import type { X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { View } from 'tamagui';

import { BarButton } from './bar-button';
import { NoticeMark, type Notice } from './notice-mark';
import { TabLabel } from './tab-label';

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

type BarPlaceProps = {
  readonly title: string;
  readonly icon: typeof X;
  readonly width: number;
  readonly active: boolean;
  readonly notice?: Notice | undefined;
  readonly onPress: () => void;
};

export function TabItem({ title, icon, width, active, notice, onPress }: BarPlaceProps) {
  return (
    <BarButton
      role="tab"
      width={width}
      aria-label={[title, notice?.text].filter(Boolean).join(', ')}
      aria-selected={active}
      onPress={onPress}
    >
      <PlaceFace title={title} icon={icon} active={active} mark={<NoticeMark notice={notice} />} />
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
      <PlaceFace title={title} icon={icon} active={active} mark={<NoticeMark notice={notice} />} />
    </BarButton>
  );
}
