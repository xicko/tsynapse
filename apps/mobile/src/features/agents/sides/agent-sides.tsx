import { t } from '@lingui/core/macro';
import { useIsFocused } from 'expo-router';
import { useState } from 'react';
import { View } from 'tamagui';

import { useArrowShortcut } from '@/keyboard/use-shortcut';
import { RestsHidden } from '@/navigation/details/rests-hidden';
import {
  activeSideMark,
  HasKeyboard,
  SideAddressHere,
  TellSideName,
  WriteAddressHere,
} from '@/navigation/details/side';
import { PaneWidth } from '@/navigation/layout-store';
import { SplitView } from '@/navigation/split/split-view';

import { DropSession } from './drop-session';
import { goToSide } from './go-to-side';
import { ShownDetails } from './shown-details';
import { changeSides } from './shown-sides';
import { keyOf, rewritten, sideMark, type SideAddress } from './sides';
import { useSides, type ShownSide } from './use-sides';

type Names = Readonly<Record<string, string>>;

const lineName = () => t`Width of the left agent`;
const hides = (name: string) => t`Hide ${name}`;

type OneSideProps = {
  readonly side: ShownSide;
  readonly hasTitleRow: boolean;
  readonly onName: (shown: string, name: string) => void;
};

function OneSide({ side, hasTitleRow, onName }: OneSideProps) {
  const { address, place, isActive, isShown, width } = side;
  const tell = (name: string) => onName(keyOf(address), name);
  const write = (wanted: SideAddress) => changeSides((sides) => rewritten(sides, address, wanted));
  const marks = { [sideMark]: place, ...(isActive ? { [activeSideMark]: '' } : {}) };
  return (
    <RestsHidden hidden={!isShown}>
      <SideAddressHere value={address}>
        <WriteAddressHere value={write}>
          <HasKeyboard value={isActive}>
            <TellSideName value={hasTitleRow ? tell : undefined}>
              <PaneWidth value={width}>
                <View flex={1} minH={0} {...marks}>
                  <ShownDetails />
                </View>
              </PaneWidth>
            </TellSideName>
          </HasKeyboard>
        </WriteAddressHere>
      </SideAddressHere>
    </RestsHidden>
  );
}

export function AgentSides() {
  const { split, sides, zones, isDivided } = useSides();
  const [names, setNames] = useState<Names>({});
  const keepName = (shown: string, name: string) =>
    setNames((known) => (known[shown] === name ? known : { ...known, [shown]: name }));
  useArrowShortcut((arrow) => {
    if (arrow === 'left' || arrow === 'right') goToSide(arrow);
  }, useIsFocused() && isDivided);
  return (
    <DropSession zones={zones}>
      <SplitView
        split={split}
        panes={sides}
        idOf={({ id }) => id}
        nameOf={({ address }) => names[keyOf(address)] ?? t`Agent`}
        nameOfLine={lineName}
        hides={hides}
      >
        {(side) => <OneSide side={side} hasTitleRow={isDivided} onName={keepName} />}
      </SplitView>
    </DropSession>
  );
}
