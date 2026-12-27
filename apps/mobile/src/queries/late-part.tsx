import { Group, Reveal, Row } from '@tsynapse/ui';
import { useState, type ComponentProps, type ReactNode } from 'react';
import { View } from 'tamagui';

import { useCameLate } from './arrives-together';

type LatePartProps = {
  readonly isHere: boolean;
  readonly label: string;
  readonly detail: string;
  readonly icon: ComponentProps<typeof Row>['icon'];
  readonly inGap?: ComponentProps<typeof Reveal>['inGap'];
  readonly pb?: '$4';
  readonly children: ReactNode;
};

export function LatePart({ isHere, label, detail, icon, inGap, pb, children }: LatePartProps) {
  const cameLate = useCameLate(isHere);
  const [isUnfolded, setUnfolded] = useState(false);
  return (
    <Reveal open={isHere} inGap={inGap} follows>
      <View pb={pb}>
        {cameLate && !isUnfolded ? (
          <Group>
            <Row title={label} detail={detail} icon={icon} onPress={() => setUnfolded(true)} />
          </Group>
        ) : (
          children
        )}
      </View>
    </Reveal>
  );
}
