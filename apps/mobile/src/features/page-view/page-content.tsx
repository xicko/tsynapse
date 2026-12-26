import { useState } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View } from 'tamagui';

import { PageFrame } from './page-frame';
import type { FrameState } from './page-frame-props';
import type { PagePlace } from './page-place';
import { ReplyStrip, type OfferWords } from './reply-strip';

type PageContentProps = {
  readonly place: PagePlace;
  readonly title: string;
  readonly words: OfferWords;
  readonly onTake: (offered: string) => void;
  readonly onState?: (state: FrameState) => void;
};

export function PageContent({ place, title, words, onTake, onState }: PageContentProps) {
  const { bottom } = useSafeAreaInsets();
  const [offered, setOffered] = useState<string>();
  const take = () => {
    if (offered === undefined) return;
    onTake(offered);
    setOffered(undefined);
  };
  return (
    <>
      <View flex={1} minH={0}>
        <PageFrame place={place} title={title} onOffered={setOffered} onState={onState} />
      </View>
      <ReplyStrip
        words={words}
        offered={offered}
        onTake={take}
        onLeave={() => setOffered(undefined)}
      />
      {offered === undefined ? <View height={bottom} /> : null}
    </>
  );
}
