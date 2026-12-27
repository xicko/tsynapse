import { Text } from '@tsynapse/ui';
import { memo } from 'react';
import { H4, YStack } from 'tamagui';

import { dataFor, type Amount } from './mock-data';
import { State, stateNames, type ShownProps, type Specimen, type SpecimenGroup } from './specimen';

export const testIdOf = ({ name, of = 'all' }: Pick<Specimen, 'name' | 'of'>): string =>
  `specimen-${name}-${of}`;

type WithAmount = { readonly amount: Amount };

function OtherStates({ data, states }: ShownProps & Pick<Specimen, 'states'>) {
  if (!states || states === 'only shows') return null;
  return stateNames.map((name) => {
    const Shown = states[name];
    return typeof Shown === 'string' ? null : (
      <State key={name} name={name}>
        <Shown data={data} />
      </State>
    );
  });
}

const Shelf = memo(function Shelf({ specimen, amount }: WithAmount & { specimen: Specimen }) {
  const { name, also = [], of, Shown, states } = specimen;
  const about = [of && `of ${of}`, also.length > 0 && `with ${also.join(', ')}`].filter(Boolean);
  const data = dataFor(amount);
  return (
    <YStack gap="$3" testID={testIdOf(specimen)}>
      <YStack>
        <Text role="heading" aria-level={5} fontSize="$4" fontWeight="600">
          {name}
        </Text>
        {about.length > 0 ? (
          <Text fontSize="$1" color="$textMuted">
            {about.join(', ')}
          </Text>
        ) : null}
      </YStack>
      <Shown key={amount} data={data} />
      <OtherStates key={`states of ${amount}`} data={data} states={states} />
    </YStack>
  );
});

export function Shelves({ group, amount }: WithAmount & { readonly group: SpecimenGroup }) {
  return (
    <YStack gap="$5">
      <H4>{group.title}</H4>
      {group.specimens.map((specimen) => (
        <Shelf key={testIdOf(specimen)} specimen={specimen} amount={amount} />
      ))}
    </YStack>
  );
}
