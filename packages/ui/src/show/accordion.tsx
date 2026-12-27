import { useId, useState, type ReactElement } from 'react';
import { Platform } from 'react-native';
import { Accordion as Parts, View, YStack } from 'tamagui';

import { Group } from '../components/group';
import { orNoName } from '../components/name-parts';
import { fromTheStart, offLook, reachable } from '../components/pressable';
import { Reveal } from '../components/reveal';
import { rowDetail, rowGap, rowShape, rowTitle } from '../components/row-shape';
import { Text } from '../components/text';
import { focusRing } from '../theme/focus-ring';

import { FoldArrow } from './fold';

export type AccordionPart = {
  readonly value: string;
  readonly title: string;
  readonly detail?: string | undefined;
  readonly icon?: ReactElement;
  readonly disabled?: boolean;
  readonly children: ReactElement | string;
};

type PartProps = Omit<AccordionPart, 'value'> & { readonly open: boolean; readonly level: number };

const onWeb = Platform.OS === 'web';

function Part({ title, detail, icon, disabled = false, open, level, children }: PartProps) {
  const id = useId();
  const controls = open ? { 'aria-controls': id } : { 'aria-controls': undefined };
  return (
    <>
      <View role="heading" {...(onWeb ? { 'aria-level': level } : {})}>
        <Parts.Trigger
          unstyled
          {...reachable}
          {...rowShape}
          flexDirection="row"
          role="button"
          cursor="pointer"
          hoverStyle={{ bg: '$surfaceHover' }}
          pressStyle={{ bg: '$surfacePress' }}
          focusVisibleStyle={focusRing}
          aria-label={[orNoName(title), detail].filter(Boolean).join(', ')}
          aria-disabled={disabled}
          {...controls}
          {...offLook(disabled)}
        >
          {icon ? <View shrink={0}>{icon}</View> : null}
          <YStack flex={1} minW={0} gap={rowGap}>
            <Text {...fromTheStart} {...rowTitle} color="$color">
              {orNoName(title)}
            </Text>
            {detail ? (
              <Text {...fromTheStart} {...rowDetail} color="$textMuted">
                {detail}
              </Text>
            ) : null}
          </YStack>
          <FoldArrow open={open} />
        </Parts.Trigger>
      </View>
      <Reveal open={open}>
        <View id={id} px="$4" pb="$3">
          {typeof children === 'string' ? (
            <Text fontSize="$3" color="$color">
              {children}
            </Text>
          ) : (
            children
          )}
        </View>
      </Reveal>
    </>
  );
}

type AccordionProps = {
  readonly parts: readonly AccordionPart[];
  readonly several?: boolean;
  readonly startsOpen?: readonly string[];
  readonly level?: number;
};

export function Accordion({ parts, several = false, startsOpen = [], level = 3 }: AccordionProps) {
  const [open, setOpen] = useState(startsOpen);
  const change = (next: readonly string[]) => {
    const opened = next.filter((value) => !open.includes(value));
    setOpen(several || opened.length === 0 ? next : opened);
  };
  return (
    <Group>
      <Parts type="multiple" value={[...open]} onValueChange={change}>
        {parts.map(({ value, ...part }) => (
          <Parts.Item key={value} value={value} disabled={part.disabled === true}>
            <Part {...part} open={open.includes(value)} level={level} />
          </Parts.Item>
        ))}
      </Parts>
    </Group>
  );
}
