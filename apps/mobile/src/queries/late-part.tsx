import { Group, Reveal, Row } from '@tsynapse/ui';
import { useState, type ComponentProps, type ReactNode } from 'react';
import { View } from 'tamagui';

import { useBelongsHere, useCameLate, type WhenItComes } from './arrives-together';

type LatePartProps = {
  readonly isHere: boolean;
  readonly isExpected?: boolean;
  readonly onlyIf?: WhenItComes;
  readonly label: string;
  readonly detail: string;
  readonly icon: ComponentProps<typeof Row>['icon'];
  readonly inGap?: ComponentProps<typeof Reveal>['inGap'];
  readonly pb?: '$4';
  readonly children: ReactNode;
};

export function LatePart({
  isHere,
  isExpected = false,
  onlyIf,
  label,
  detail,
  icon,
  inGap,
  pb,
  children,
}: LatePartProps) {
  const cameLate = useCameLate(isHere);
  const [isUnfolded, setUnfolded] = useState(false);
  const belongsHere = useBelongsHere(isHere, onlyIf);
  const isWhole = isHere && (isUnfolded || !cameLate);
  return (
    <Reveal open={belongsHere || isExpected} inGap={inGap} follows>
      <View pb={pb}>
        {isWhole ? (
          children
        ) : (
          <Group>
            <Row
              title={label}
              detail={detail}
              icon={icon}
              busy={isUnfolded}
              onPress={() => setUnfolded(true)}
            />
          </Group>
        )}
      </View>
    </Reveal>
  );
}
