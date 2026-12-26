import { Children, type ComponentType, type ReactNode } from 'react';
import { Text, YStack } from 'tamagui';

import type { MockData } from './mock-data';

export type ShownProps = { readonly data: MockData };

export type Specimen = {
  readonly name: string;
  readonly also?: readonly string[];
  readonly Shown: ComponentType<ShownProps>;
};

export type SpecimenGroup = {
  readonly title: string;
  readonly specimens: readonly Specimen[];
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

export function Nothing({ children }: { readonly children?: ReactNode }) {
  if (Children.count(children) > 0) return children;
  return (
    <Text fontSize="$1" color="$textMuted">
      Shows nothing with this data
    </Text>
  );
}

export const nothingHappens = (): void => undefined;
