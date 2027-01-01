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
import { View, XStack } from 'tamagui';

import { QuietCat } from '@/characters/quiet-cat';

import { useUpdateOfferStore, type OfferPhase, type UpdateOffer } from './update-offer';

export const updateSheet = 'update-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'update-sheet': SheetDefinition;
  }
}

const titles: Readonly<Record<OfferPhase, string>> = {
  asks: t`New update`,
  downloads: t`The new version is on its way`,
  installs: t`The new version is being installed`,
  failed: t`The update did not work`,
};

const close = () => void SheetManager.hide(updateSheet);

function Actions({ offer }: { readonly offer: UpdateOffer }) {
  const isStarting = useUpdateOfferStore((store) => store.isStarting);
  const press = useUpdateOfferStore((store) => store.press);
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
        busy={isStarting}
        onPress={press}
      >
        {asks ? t`Update now` : t`Try again`}
      </SheetButton>
    </>
  );
}

function Question({ offer }: { readonly offer: UpdateOffer }) {
  const { phase, text, facts, percent } = offer;
  return (
    <>
      <XStack items="center" gap="$3">
        <Swap at={phase} style={{ flex: 1, minWidth: 0 }}>
          <Spoken role="status" gap="$2">
            <Text>{text}</Text>
            {facts ? (
              <Text fontSize="$2" color="$textMuted" fontVariant={['tabular-nums']}>
                {facts}
              </Text>
            ) : null}
          </Spoken>
        </Swap>
        <QuietCat scene="looksAround" />
      </XStack>
      <Reveal open={percent !== undefined} inGap="$4">
        <XStack items="center" gap="$3">
          <View flex={1}>
            <ProgressBar label={t`Download of the new version`} percent={percent ?? 100} />
          </View>
          <View minW="$4" items="flex-end" aria-hidden>
            <Text fontSize="$2" color="$textMuted" fontVariant={['tabular-nums']}>
              {`${percent ?? 100}%`}
            </Text>
          </View>
        </XStack>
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
  useEffect(() => useUpdateOfferStore.setState({ isShown: true }), []);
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
