import { motion, settle } from '@tsynapse/ui';
import { ScrollView } from 'react-native';
import Animated, { css, cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { Text, View, XStack } from 'tamagui';

import { columnStyle } from '@/components/page-column';
import { reachable } from '@/components/reachable';

import { useBelowBar } from '../bottom-bar';
import { PlainText } from '../text/plain-text-view';

import { keepsFocus } from './keeps-focus';
import type { Suggestion } from './suggestion';
import type { Suggestions } from './use-suggestions';

const rowHeight = 44;
const frame = 1;
const inset = 4;
const mostRows = 7;
const gap = 8;
const curve = cubicBezier(...settle);
const appearing = css.keyframes({ from: { opacity: 0 }, to: { opacity: 1 } });
const untilItIsWorthANote = 250;

type OptionProps = {
  readonly id: string;
  readonly suggestion: Suggestion;
  readonly isMarked: boolean;
  readonly onChoose: () => void;
};

function Option({ id, suggestion: { name, about }, isMarked, onChoose }: OptionProps) {
  return (
    <XStack
      {...reachable}
      id={id}
      role="option"
      aria-selected={isMarked}
      aria-label={about ? `${name}, ${about}` : name}
      height={rowHeight}
      px="$3"
      gap="$3"
      items="center"
      rounded="$3"
      cursor="pointer"
      bg={isMarked ? '$controlHover' : 'transparent'}
      hoverStyle={{ bg: '$controlHover' }}
      pressStyle={{ bg: '$controlPress' }}
      onPress={onChoose}
    >
      <PlainText select="none" fontSize="$3" numberOfLines={1} shrink={about ? 0 : 1} maxW="70%">
        {name}
      </PlainText>
      <PlainText select="none" flex={1} minW={0} fontSize="$2" color="$textMuted" numberOfLines={1}>
        {about}
      </PlainText>
    </XStack>
  );
}

export function SuggestionList({ suggestions }: { readonly suggestions: Suggestions }) {
  const { label, items, note, listId, optionId, markedIndex, fieldHeight, choose } = suggestions;
  const below = useBelowBar();
  const isCalm = useReducedMotion();
  const rows = Math.min(Math.max(items.length, 1), mostRows);
  const moves = {
    animationName: appearing,
    animationDuration: motion.quick,
    animationDelay: items.length > 0 ? 0 : untilItIsWorthANote,
    animationTimingFunction: curve,
    animationFillMode: 'backwards',
    transitionProperty: 'height',
    transitionDuration: motion.standard,
    transitionTimingFunction: curve,
  } as const;
  const asList: object = { id: listId, role: 'listbox', 'aria-label': label };
  return (
    <View
      position="absolute"
      t={gap}
      b={fieldHeight + below + gap}
      l={0}
      r={0}
      justify="flex-end"
      pointerEvents="box-none"
    >
      <Animated.View
        style={[
          columnStyle('text'),
          { height: rows * rowHeight + 2 * (frame + inset), flexShrink: 1, minHeight: 0 },
          isCalm ? undefined : moves,
        ]}
      >
        <View
          {...keepsFocus}
          flex={1}
          minH={0}
          bg="$raised"
          borderWidth={frame}
          borderColor="$borderColor"
          rounded="$4"
          overflow="hidden"
        >
          {note ? (
            <Text role="status" px="$4" py="$3" fontSize="$3" color="$textMuted" numberOfLines={1}>
              {note}
            </Text>
          ) : (
            <ScrollView
              {...asList}
              keyboardShouldPersistTaps="always"
              contentContainerStyle={{ padding: inset }}
            >
              {items.map((suggestion, index) => (
                <Option
                  key={suggestion.insert}
                  id={optionId(index)}
                  suggestion={suggestion}
                  isMarked={index === markedIndex}
                  onChoose={() => choose(suggestion)}
                />
              ))}
            </ScrollView>
          )}
        </View>
      </Animated.View>
    </View>
  );
}
