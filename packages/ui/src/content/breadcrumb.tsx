import { t } from '@lingui/core/macro';
import { ChevronLeft, ChevronRight, Ellipsis } from '@tamagui/lucide-icons';
import { useDirection } from '@tamagui/use-direction';
import type { ReactNode } from 'react';
import { styled, View, XStack } from 'tamagui';

import { IconButton } from '../components/icon-button';
import { Name } from '../components/name';
import { readAsOne, reachable } from '../components/pressable';
import { showMenu } from '../menu/show-menu';
import { focusRing } from '../theme/focus-ring';

import { isCurrentPage } from './shown/current-page';

export type Step = {
  readonly key: string;
  readonly name: string;
  readonly onPress: () => void;
};

type BreadcrumbProps = {
  readonly label?: string;
  readonly steps: readonly Step[];
  readonly here: string;
};

const mostSteps = 3;

const StepFrame = styled(View, {
  tag: 'button',
  justify: 'center',
  maxW: '100%',
  minW: '$8',
  minH: '$8',
  px: '$2',
  py: '$0',
  borderWidth: '$0',
  rounded: '$4',
  bg: 'transparent',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: focusRing,
});

function Part({ first = false, children }: { readonly first?: boolean; children: ReactNode }) {
  const Chevron = useDirection() === 'rtl' ? ChevronLeft : ChevronRight;
  return (
    <XStack role="listitem" items="center" maxW="100%" shrink={1}>
      {first ? null : (
        <View aria-hidden shrink={0}>
          <Chevron size="$icon.small" color="$textFaint" />
        </View>
      )}
      {children}
    </XStack>
  );
}

function StepButton({ name, onPress }: Pick<Step, 'name' | 'onPress'>) {
  return (
    <StepFrame {...reachable} role="button" shrink={1} onPress={onPress}>
      <Name fontSize="$3" color="$textMuted" lines={1}>
        {name}
      </Name>
    </StepFrame>
  );
}

export function Breadcrumb({ label = t`Where this page is`, steps, here }: BreadcrumbProps) {
  const isLong = steps.length > mostSteps;
  const [first] = steps;
  const hidden = isLong ? steps.slice(1, -1) : [];
  const shown = isLong ? steps.slice(-1) : steps.slice(1);
  return (
    <View role="navigation" aria-label={label}>
      <XStack role="list" items="center" flexWrap="wrap">
        {first ? (
          <Part first>
            <StepButton name={first.name} onPress={first.onPress} />
          </Part>
        ) : null}
        {hidden.length > 0 ? (
          <Part>
            <IconButton
              large
              label={t`${{ count: hidden.length }} pages between`}
              icon={Ellipsis}
              iconColor="$textMuted"
              aria-haspopup="menu"
              onPress={(pressed) =>
                showMenu(
                  label,
                  hidden.map(({ key, name, onPress }) => ({
                    name: key,
                    label: name,
                    run: onPress,
                  })),
                  pressed,
                )
              }
            />
          </Part>
        ) : null}
        {shown.map(({ key, name, onPress }) => (
          <Part key={key}>
            <StepButton name={name} onPress={onPress} />
          </Part>
        ))}
        <Part first={!first}>
          <View {...readAsOne} {...isCurrentPage} shrink={1} justify="center" minH="$8" px="$2">
            <Name fontSize="$3" fontWeight="600" color="$color" lines={1}>
              {here}
            </Name>
          </View>
        </Part>
      </XStack>
    </View>
  );
}
