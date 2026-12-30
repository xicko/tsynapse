import { StateRing } from '@tsynapse/ui';
import { View } from 'tamagui';

import { characterOf } from '@/characters/characters';
import { ComputerMark } from '@/features/devices/computer-mark';
import { useLookOf } from '@/features/devices/devices-queries';

import type { Work } from './use-work';

type LiveSignProps = { readonly nodeId: string; readonly sign: Work['sign'] };

export function LiveSign({ nodeId, sign }: LiveSignProps) {
  const { data: look } = useLookOf(nodeId);
  if (!characterOf(look?.character)) return <StateRing state={sign} />;
  const isAtWork = sign === 'working';
  return (
    <View aria-hidden>
      <ComputerMark id={nodeId} isAtWork={isAtWork} moves={isAtWork} />
    </View>
  );
}
