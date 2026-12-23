import { useWindowDimensions } from 'react-native';
import { ScrollView, YStack } from 'tamagui';

import { useNow } from '@/time/use-now';

import { TransferRow } from './transfer-row';
import { useTransfers } from './use-transfers';

const shareOfScreen = 0.4;

export function TransfersPanel() {
  const { height } = useWindowDimensions();
  const now = useNow();
  const transfers = useTransfers();
  if (transfers.length === 0) return null;
  return (
    <ScrollView grow={0} shrink={0} maxH={height * shareOfScreen} aria-label="Transfers">
      <YStack gap="$2" px="$3">
        {transfers.map((transfer) => (
          <TransferRow key={transfer.record.id} transfer={transfer} now={now} />
        ))}
      </YStack>
    </ScrollView>
  );
}
