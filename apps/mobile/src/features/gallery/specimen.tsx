import { Text } from '@tsynapse/ui';
import type { ComponentType, ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import type { MockData } from './mock-data';

export type ShownProps = { readonly data: MockData };

export const stateNames = ['disabled', 'busy', 'error', 'empty'] as const;

type ReasonWithout = string;
type States = Readonly<
  Record<(typeof stateNames)[number], ComponentType<ShownProps> | ReasonWithout>
>;

export type Specimen = {
  readonly name: string;
  readonly also?: readonly string[];
  readonly of?: string;
  readonly Shown: ComponentType<ShownProps>;
  readonly states?: States | 'only shows';
};

export type SpecimenGroup = {
  readonly title: string;
  readonly specimens: readonly Specimen[];
};

export type SpecimenOfFamily = Omit<Specimen, 'of'> & Required<Pick<Specimen, 'states'>>;

export type Family = {
  readonly title: string;
  readonly folder: string;
  readonly specimens: readonly SpecimenOfFamily[];
};

type StateProps = { readonly name: string; readonly children: ReactNode };

export function State({ name, children }: StateProps) {
  return (
    <YStack gap="$1.5">
      <Text fontSize="$1" color="$textMuted">
        {name}
      </Text>
      {children}
    </YStack>
  );
}

export function InLine({ children }: { readonly children: ReactNode }) {
  return (
    <XStack items="center" flexWrap="wrap" gap="$3">
      {children}
    </XStack>
  );
}

export const nothingHappens = (): void => undefined;
