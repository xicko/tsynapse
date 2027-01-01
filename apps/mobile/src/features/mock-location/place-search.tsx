import { t } from '@lingui/core/macro';
import type { GeoPoint, MapPlace } from '@tsynapse/api';
import { Problem, Reveal, Row, SearchField, shadow, Text } from '@tsynapse/ui';
import { useState } from 'react';
import { Keyboard } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { problemOf } from '@/hub/failure';

import { useFindPlaces } from './mock-location-queries';
import { readPoint } from './typed-point';

const leastLetters = 2;

type FoundProps = {
  readonly places: readonly MapPlace[];
  readonly onChoose: (place: MapPlace) => void;
};

function Found({ places, onChoose }: FoundProps) {
  if (places.length === 0) {
    return <Text p="$3" color="$textMuted">{t`No place found`}</Text>;
  }
  return places.map((place) => {
    const [name = '', ...rest] = place.name.split(', ');
    return (
      <Row
        key={`${place.latitude} ${place.longitude}`}
        title={name}
        detail={rest.join(', ')}
        icon="place"
        onPress={() => onChoose(place)}
      />
    );
  });
}

export function PlaceSearch({ onFound }: { readonly onFound: (point: GeoPoint) => void }) {
  const [typed, setTyped] = useState('');
  const search = useFindPlaces();
  const words = typed.trim();

  const write = (text: string) => {
    setTyped(text);
    search.reset();
  };
  const take = ({ latitude, longitude }: GeoPoint) => {
    write('');
    Keyboard.dismiss();
    onFound({ latitude, longitude });
  };
  const submit = () => {
    const point = readPoint(words);
    if (point) take(point);
    else if (words.length >= leastLetters) search.mutate(words);
  };

  return (
    <YStack gap="$2">
      <XStack>
        <SearchField
          floats
          label={t`Place or coordinates`}
          value={typed}
          busy={search.isPending}
          onChange={write}
          onSubmit={submit}
        />
      </XStack>
      <View rounded="$4" bg="$raised" boxShadow={shadow.raised} overflow="hidden">
        <Reveal open={search.data !== undefined || search.isError}>
          {search.isError ? (
            <Problem px="$3" py="$3">
              {problemOf(search.error)}
            </Problem>
          ) : (
            <Found places={search.data?.items ?? []} onChoose={take} />
          )}
        </Reveal>
      </View>
    </YStack>
  );
}
