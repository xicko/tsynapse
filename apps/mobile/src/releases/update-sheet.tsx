import { BottomSheet, Reveal, SheetButton, SheetButtons, Swap } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { SheetManager, type SheetDefinition } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { ProgressBar } from '@/features/files/progress-bar';

import { useUpdateOffer, type OfferPhase, type UpdateOffer } from './update-offer';

export const updateSheet = 'update-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'update-sheet': SheetDefinition;
  }
}

const titles: Readonly<Record<OfferPhase, string>> = {
  asks: 'Do you want to update?',
  downloads: 'The new version is on its way',
  installs: 'The new version is being installed',
  failed: 'The update did not work',
};

const close = () => void SheetManager.hide(updateSheet);

function Actions({ offer }: { readonly offer: UpdateOffer }) {
  const [pressedAt, setPressedAt] = useState<OfferPhase>();
  const starts = pressedAt === offer.phase;
  const install = () => {
    setPressedAt(offer.phase);
    offer.install();
  };
  if (offer.phase === 'downloads' || offer.phase === 'installs') {
    return <SheetButton onPress={close}>Hide</SheetButton>;
  }
  return (
    <>
      <SheetButton onPress={close}>{offer.phase === 'asks' ? 'Later' : 'Close'}</SheetButton>
      <SheetButton look="primary" busy={starts} onPress={install}>
        {offer.phase === 'asks' ? 'Update now' : 'Try again'}
      </SheetButton>
    </>
  );
}

function Question({ offer }: { readonly offer: UpdateOffer }) {
  const { phase, text, percent } = offer;
  return (
    <>
      <Swap at={phase}>
        <YStack gap="$2" aria-live="polite">
          <Text>{text}</Text>
          {phase === 'asks' ? (
            <Text fontSize="$2" color="$textMuted">
              After “Later” it asks again tomorrow. Settings has it at any time.
            </Text>
          ) : null}
        </YStack>
      </Swap>
      <Reveal open={percent !== undefined}>
        <ProgressBar label="Download of the new version" percent={percent ?? 100} />
      </Reveal>
      <SheetButtons>
        <Actions offer={offer} />
      </SheetButtons>
    </>
  );
}

export function UpdateSheet() {
  const offer = useUpdateOffer((store) => store.offer);
  const [last, setLast] = useState(offer);
  if (offer && offer !== last) setLast(offer);
  useEffect(() => {
    if (!offer) close();
  }, [offer]);
  return (
    <BottomSheet
      id={updateSheet}
      title={titles[last?.phase ?? 'asks']}
      subtitle={last && `Version ${last.release}`}
    >
      {last ? <Question offer={last} /> : null}
    </BottomSheet>
  );
}
