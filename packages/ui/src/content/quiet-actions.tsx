import { Ellipsis, type X } from '@tamagui/lucide-icons';
import {
  useCallback,
  useLayoutEffect,
  useRef,
  useState,
  type ComponentRef,
  type ReactNode,
} from 'react';
import { useWindowDimensions, View, type LayoutChangeEvent } from 'react-native';

import { FadeIn } from '../components/fade-in';
import { boxOf } from '../components/measured';
import { QuietButton } from '../components/quiet-button';
import { useQuietSizes } from '../components/touched';
import { showMenu } from '../menu/show-menu';
import type { QuietSizes } from '../theme/quiet-sizes';
import { scale } from '../theme/scale';

import { howManyFit, type Widths } from './shown/how-many-fit';

export type QuietAction = {
  readonly name: string;
  readonly words: string;
  readonly others?: readonly string[];
  readonly label?: string;
  readonly icon: typeof X;
  readonly opensDialog?: boolean;
  readonly disabled?: boolean;
  readonly inMenu?: boolean;
  readonly run: () => void;
};

type Element = ComponentRef<typeof View>;
type Measured = { readonly of: string; readonly widths: Widths };

const rowOf = ({ touched, around }: QuietSizes) =>
  ({
    flexDirection: 'row',
    alignItems: 'center',
    minHeight: touched,
    marginHorizontal: scale.space['-2'],
    marginVertical: -around,
  }) as const;
const asWideAsItsWords = { flexShrink: 0, maxWidth: '100%' } as const;
const withGap = { ...asWideAsItsWords, paddingInlineEnd: scale.space['0.5'] } as const;
const outOfSight = { position: 'absolute', opacity: 0 } as const;
const onlyMeasured = { 'aria-hidden': true, pointerEvents: 'none' } as const;

const widestOf = ({ words, others }: QuietAction) => others?.join(' ') ?? words;
const widthOf = (element: Element | null | undefined) => boxOf(element)?.width ?? 0;

function useRoom(wanted: string, names: readonly string[], hasMenu: boolean) {
  const frame = useRef<Element>(null);
  const stays = useRef<Element>(null);
  const moreButton = useRef<Element>(null);
  const each = useRef(new Map<string, Element>());
  const [room, setRoom] = useState(0);
  const [measured, setMeasured] = useState<Measured>();
  const isKnown = measured?.of === wanted;

  const measure = useCallback(() => {
    const width = widthOf(frame.current);
    if (width === 0) return;
    setRoom(width);
    if (isKnown) return;
    const widths = {
      stays: widthOf(stays.current),
      each: names.map((name) => widthOf(each.current.get(name))),
      more: widthOf(moreButton.current),
    };
    setMeasured({ of: wanted, widths });
  }, [isKnown, names, wanted]);

  useLayoutEffect(() => {
    if (!isKnown) measure();
  }, [isKnown, measure]);

  const keep = (name: string) => (element: Element | null) => {
    if (element) each.current.set(name, element);
    else each.current.delete(name);
  };
  const onLayout = ({ nativeEvent }: LayoutChangeEvent) => {
    if (Math.abs(nativeEvent.layout.width - room) >= 1) measure();
  };
  const fits = isKnown ? howManyFit(measured.widths, room, hasMenu) : names.length;
  return { frame, stays, moreButton, keep, isKnown, fits, onLayout };
}

type QuietActionsProps = {
  readonly more: string;
  readonly actions?: readonly QuietAction[];
  readonly children?: ReactNode;
};

const noActions: readonly QuietAction[] = [];

export function QuietActions({ more, actions = noActions, children }: QuietActionsProps) {
  const { fontScale } = useWindowDimensions();
  const sizes = useQuietSizes();
  const beside = actions.filter(({ inMenu = false }) => !inMenu);
  const always = actions.filter(({ inMenu = false }) => inMenu);
  const wanted = [fontScale, sizes.letters, ...beside.map(widestOf)].join('\n');
  const names = beside.map(({ name }) => name);
  const room = useRoom(wanted, names, always.length > 0);
  const { frame, stays, moreButton, keep, isKnown, fits, onLayout } = room;
  const hidden = [...beside.slice(fits), ...always];
  const hasMore = hidden.length > 0;
  const possible = hidden.filter(({ disabled = false }) => !disabled);
  const items = possible.map(({ name, words, label = words, icon, run }) => ({
    name,
    label,
    icon,
    run,
  }));
  return (
    <View ref={frame} style={rowOf(sizes)} onLayout={onLayout}>
      <View ref={stays} style={asWideAsItsWords}>
        <View style={{ flexDirection: 'row' }}>{children}</View>
      </View>
      {beside
        .slice(0, fits)
        .map(({ name, words, others, label, icon, opensDialog, disabled, run }) => (
          <View key={name} ref={keep(name)} style={withGap}>
            <FadeIn>
              <QuietButton
                icon={icon}
                disabled={disabled ?? false}
                {...(others ? { others } : {})}
                {...(label ? { 'aria-label': label } : {})}
                {...(opensDialog ? { 'aria-haspopup': 'dialog' } : {})}
                onPress={run}
              >
                {words}
              </QuietButton>
            </FadeIn>
          </View>
        ))}
      {hasMore || !isKnown ? (
        <View
          ref={moreButton}
          {...(hasMore ? {} : onlyMeasured)}
          style={hasMore ? asWideAsItsWords : outOfSight}
        >
          <QuietButton
            icon={Ellipsis}
            aria-label={more}
            aria-haspopup="menu"
            disabled={possible.length === 0}
            onPress={(pressed) => showMenu(more, items, pressed)}
          />
        </View>
      ) : null}
    </View>
  );
}
