import { t } from '@lingui/core/macro';
import { useId, useMemo, useState } from 'react';
import { Platform, useWindowDimensions } from 'react-native';
import { Spinner, View, YStack } from 'tamagui';

import { Button } from '../../components/button';
import { closestFirst } from '../../components/closest-first';
import { FadeIn } from '../../components/fade-in';
import { Problem } from '../../components/problem';
import { SearchField } from '../../components/search-field';
import { Text } from '../../components/text';
import { SheetList } from '../../sheets';
import { scale } from '../../theme/scale';

import { keysOfList } from './keys-of-list';
import { chosenFirst, useListed, type Listed, type ListedSource } from './listed';
import { ListedLine } from './listed-line';

const shareOfWindow = 0.36;
const shortWait = 200;
const isWeb = Platform.OS === 'web';
const atTheStart = 12;

type ChooseFromListProps = {
  readonly label: string;
  readonly searchLabel: string;
  readonly source: ListedSource;
  readonly atFirst: readonly string[];
  readonly chosen: readonly string[];
  readonly several?: boolean;
  readonly onChoose: (value: string) => void;
};

const foundBy = ({ label, detail = '', foundBy: more = '' }: Listed) => ({
  name: label,
  others: `${detail} ${more}`,
});

function useTallestSoFar() {
  const [tallest, setTallest] = useState(0);
  const measure = (height: number) => setTallest((before) => Math.max(before, height));
  return { tallest, measure };
}

export function ChooseFromList({
  label,
  searchLabel,
  source,
  atFirst,
  chosen,
  several = false,
  onChoose,
}: ChooseFromListProps) {
  const listId = useId();
  const maxHeight = Math.round(useWindowDimensions().height * shareOfWindow);
  const { tallest, measure } = useTallestSoFar();
  const [typed, setTyped] = useState('');
  const [wanted, setWanted] = useState(0);
  const { loaded, retry } = useListed(source);
  const all = useMemo(
    () => (typeof loaded === 'object' ? chosenFirst(loaded, atFirst) : []),
    [loaded, atFirst],
  );
  const shown = useMemo(() => closestFirst(all, typed, foundBy), [all, typed]);
  const place = Math.min(wanted, shown.length - 1);
  const idOf = (index: number) => `${listId}-${index}`;
  const choose = () => {
    const entry = shown[place];
    if (entry) onChoose(entry.value);
  };

  const list = (
    <SheetList
      toTheEdges={false}
      data={shown}
      keyExtractor={({ value }: Listed) => value}
      extraData={[place, chosen]}
      initialNumToRender={atTheStart}
      keyboardShouldPersistTaps="handled"
      style={{ maxHeight, flexGrow: 0 }}
      renderItem={({ item, index }: { readonly item: Listed; readonly index: number }) => (
        <ListedLine
          entry={item}
          id={idOf(index)}
          place={index}
          count={shown.length}
          several={several}
          chosen={chosen.includes(item.value)}
          pointedAt={isWeb && index === place}
          onChoose={onChoose}
        />
      )}
      {...({
        id: listId,
        role: isWeb ? 'listbox' : 'list',
        'aria-label': label,
        ...(isWeb && several ? { 'aria-multiselectable': true } : {}),
      } as object)}
    />
  );

  const nothing =
    loaded === 'failed' ? (
      <YStack gap="$3" items="center">
        <Problem text="center">{t`The list could not be loaded.`}</Problem>
        <Button onPress={retry}>{t`Try again`}</Button>
      </YStack>
    ) : loaded === undefined ? (
      <FadeIn after={shortWait}>
        <Spinner aria-label={t`Loading the list`} size="small" color="$textMuted" />
      </FadeIn>
    ) : (
      <Text role="status" text="center" color="$textMuted">
        {typed ? t`Nothing found` : t`Nothing to choose from`}
      </Text>
    );

  return (
    <YStack gap="$3">
      <SearchField
        label={searchLabel}
        value={typed}
        onChange={(text) => {
          setTyped(text);
          setWanted(0);
        }}
        list={{
          id: listId,
          pointedAt: place < 0 ? undefined : idOf(place),
          onKeyPress: keysOfList({ place, count: shown.length, goTo: setWanted, choose }),
        }}
      />
      <View
        minH={Math.max(tallest, scale.size[11])}
        justify={shown.length > 0 ? 'flex-start' : 'center'}
        onLayout={({ nativeEvent }) => measure(nativeEvent.layout.height)}
      >
        {shown.length > 0 ? list : nothing}
      </View>
    </YStack>
  );
}
