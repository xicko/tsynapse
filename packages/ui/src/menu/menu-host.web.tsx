import { Check } from '@tamagui/lucide-icons';
import { useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent } from 'react';
import { StyleSheet } from 'react-native';
import { styled, View, XStack, YStack } from 'tamagui';

import { Text } from '../components/text';
import { oneOff } from '../theme/one-off';
import { scale } from '../theme/scale';
import { focusRing } from '../theme/focus-ring';
import { shadow } from '../theme/shadows';

import { closeMenu, useOpenedMenu, type MenuItem, type OpenedMenu } from './open-menu';
import { partsOf } from './parts';

const widest = oneOff(320, 'it fits on the smallest phone');
const edge = 8;
const tallest = 560;
const apart = {
  mt: '$1',
  pt: '$1',
  borderTopWidth: '$line.hairline',
  borderColor: '$borderColor',
} as const;

const Entry = styled(XStack, {
  tag: 'button',
  role: 'menuitem',
  items: 'center',
  gap: '$3',
  shrink: 0,
  minH: '$true',
  px: '$3',
  py: '$1.5',
  borderWidth: 0,
  rounded: '$3',
  bg: 'transparent',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: { bg: '$surfaceHover', ...focusRing },
  variants: {
    off: { true: { cursor: 'default', hoverStyle: { bg: 'transparent' } } },
  } as const,
});

const oneOfSeveral = (chosen: boolean) =>
  ({ role: 'menuitemradio', 'aria-checked': chosen }) as object;

function MenuEntry({ label, detail, icon: Icon, danger = false, blocked, chosen, run }: MenuItem) {
  const off = blocked !== undefined;
  const more = blocked ?? detail;
  const choose = () => {
    if (off) return;
    closeMenu();
    run();
  };
  return (
    <Entry
      off={off}
      {...(chosen === undefined ? {} : oneOfSeveral(chosen))}
      aria-disabled={off}
      onPress={choose}
    >
      {Icon ? (
        <Icon size={scale.icon.standard} color={danger ? '$dangerText' : '$textMuted'} />
      ) : null}
      <YStack flex={1}>
        <Text
          text="left"
          fontSize="$3"
          numberOfLines={2}
          color={off ? '$textMuted' : danger ? '$dangerText' : '$color'}
        >
          {label}
        </Text>
        {more ? (
          <Text text="left" fontSize="$2" color="$textMuted">
            {more}
          </Text>
        ) : null}
      </YStack>
      {chosen ? <Check size="$icon.standard" color="$accentText" /> : null}
    </Entry>
  );
}

const entriesOf = (box: Element) => [...box.querySelectorAll<HTMLElement>('[role^="menuitem"]')];

function placeAfter(key: string, place: number, entries: readonly HTMLElement[]): number {
  const count = entries.length;
  if (key === 'ArrowDown') return (place + 1) % count;
  if (key === 'ArrowUp') return (place - 1 + count) % count;
  if (key === 'Home') return 0;
  if (key === 'End') return count - 1;
  if (key.length !== 1) return -1;
  const next = [...entries.slice(place + 1), ...entries.slice(0, place + 1)];
  const letter = key.toLowerCase();
  const found = next.find(({ textContent }) => textContent.toLowerCase().startsWith(letter));
  return found ? entries.indexOf(found) : -1;
}

function onKeyDown(event: KeyboardEvent<HTMLElement>): void {
  if (event.metaKey || event.ctrlKey || event.altKey) return;
  if (event.key === 'Escape' || event.key === 'Tab') {
    event.preventDefault();
    closeMenu();
    return;
  }
  const entries = entriesOf(event.currentTarget);
  const place = entries.findIndex((entry) => entry === document.activeElement);
  const next = entries[placeAfter(event.key, place, entries)];
  if (!next || event.key === ' ') return;
  event.preventDefault();
  next.focus();
}

const keys = { onKeyDown } as object;
const closesOnRightClick = {
  onContextMenu: (event: Event) => {
    event.preventDefault();
    closeMenu();
  },
} as object;

function useClosesWithTheWindow(): void {
  useEffect(() => {
    window.addEventListener('blur', closeMenu);
    window.addEventListener('resize', closeMenu);
    return () => {
      window.removeEventListener('blur', closeMenu);
      window.removeEventListener('resize', closeMenu);
    };
  }, []);
}

function Menu({ title, items, x, y, leave, above = false }: OpenedMenu) {
  const box = useRef<HTMLElement>(null);
  const [place, setPlace] = useState({ left: edge, top: y });
  useClosesWithTheWindow();

  useLayoutEffect(() => {
    if (!box.current) return;
    const { offsetWidth: width, offsetHeight: height } = box.current;
    const lowest = window.innerHeight - height - edge;
    setPlace({
      left: Math.max(edge, Math.min(x, window.innerWidth - width - edge)),
      top: Math.max(edge, above || y > lowest ? Math.min(y - height, lowest) : y),
    });
    const entries = entriesOf(box.current);
    const chosen = entries.find((entry) => entry.getAttribute('aria-checked') === 'true');
    if (chosen) {
      box.current.scrollTop = chosen.offsetTop - (height - chosen.offsetHeight) / 2;
    }
    (chosen ?? entries[0])?.focus({ preventScroll: true });
    return leave;
  }, [x, y, leave, above]);

  return (
    <View
      testID="menu-backdrop"
      style={StyleSheet.absoluteFill}
      z="$menu"
      onPress={closeMenu}
      {...closesOnRightClick}
    >
      <YStack
        ref={box as never}
        animation="quick"
        animateOnly={['opacity']}
        enterStyle={{ opacity: 0 }}
        opacity={1}
        role="menu"
        aria-label={title}
        position="absolute"
        {...place}
        width={'max-content' as never}
        minW="$width.short"
        maxW={widest}
        maxH={Math.min(tallest, window.innerHeight - 2 * edge)}
        p="$1"
        bg="$raised"
        rounded="$4"
        borderWidth="$line.hairline"
        borderColor="$borderColor"
        boxShadow={shadow.menu}
        style={{ overflowX: 'hidden', overflowY: 'auto' } as object}
        onPress={(event) => event.stopPropagation()}
        {...keys}
      >
        {partsOf(items).map((part, index) => (
          <YStack
            key={part.items[0]?.name}
            {...(part.name ? { role: 'group', 'aria-label': part.name } : {})}
            {...(index > 0 ? apart : {})}
            position="static"
          >
            {part.items.map((item) => (
              <MenuEntry key={item.name} {...item} />
            ))}
          </YStack>
        ))}
      </YStack>
    </View>
  );
}

export function MenuHost() {
  const menu = useOpenedMenu();
  return menu ? <Menu key={`${menu.x} ${menu.y}`} {...menu} /> : null;
}
