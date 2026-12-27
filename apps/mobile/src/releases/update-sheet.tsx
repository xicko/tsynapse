import { t } from '@lingui/core/macro';
import {
  BottomSheet,
  ProgressBar,
  Reveal,
  SheetButton,
  SheetButtons,
  Spoken,
  Swap,
  Text,
} from '@tsynapse/ui';
import { SheetManager, type SheetDefinition } from '@tsynapse/ui/sheets';
import { useEffect, useState } from 'react';
import { XStack } from 'tamagui';

import { QuietCat } from '@/features/devices/characters/quiet-cat';

import { useUpdateOfferStore, type OfferPhase, type UpdateOffer } from './update-offer';

export const updateSheet = 'update-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'update-sheet': SheetDefinition;
  }
}

const titles: Readonly<Record<OfferPhase, string>> = {
  asks: t`Do you want to update?`,
  downloads: t`The new version is on its way`,
  installs: t`The new version is being installed`,
  failed: t`The update did not work`,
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
    return (
      <SheetButton icon="dismiss" onPress={close}>
        {t`Hide`}
      </SheetButton>
    );
  }
  const asks = offer.phase === 'asks';
  return (
    <>
      <SheetButton icon={asks ? 'later' : 'dismiss'} onPress={close}>
        {asks ? t`Later` : t`Close`}
      </SheetButton>
      <SheetButton
        look="primary"
        icon={asks ? 'download' : 'again'}
        busy={starts}
        onPress={install}
      >
        {asks ? t`Update now` : t`Try again`}
      </SheetButton>
    </>
  );
}

function Question({ offer }: { readonly offer: UpdateOffer }) {
  const { phase, text, percent } = offer;
  return (
    <>
      <Swap at={phase}>
        <XStack items="flex-end" gap="$3">
          <Spoken role="status" gap="$2" flex={1} minW={0}>
            <Text>{text}</Text>
          </Spoken>
          {phase === 'asks' ? <QuietCat scene="looksAround" /> : null}
        </XStack>
      </Swap>
      <Reveal open={percent !== undefined}>
        <ProgressBar label={t`Download of the new version`} percent={percent ?? 100} />
      </Reveal>
      <SheetButtons>
        <Actions offer={offer} />
      </SheetButtons>
    </>
  );
}

export function UpdateSheet() {
  const offer = useUpdateOfferStore((store) => store.offer);
  const [last, setLast] = useState(offer);
  if (offer && offer !== last) setLast(offer);
  useEffect(() => {
    if (!offer) close();
  }, [offer]);
  const version = last?.release;
  return (
    <BottomSheet
      id={updateSheet}
      title={titles[last?.phase ?? 'asks']}
      subtitle={version && t`Version ${version}`}
    >
      {last ? <Question offer={last} /> : null}
    </BottomSheet>
  );
}
