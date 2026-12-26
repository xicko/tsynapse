import { ChoiceGroup, EmptyState, SearchField } from '@tsynapse/ui';
import { useState } from 'react';
import { FlatList } from 'react-native';
import { Text, View, XStack, YStack } from 'tamagui';

import { columnStyle, PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { isMissing } from '@/hub/is-missing';
import { QueryView } from '@/queries/query-view';

import { LibraryRow } from './library-row';
import { useLicenses, type Program } from './license-queries';
import { withWords, type Library } from './read-list';

const programs = [
  { value: 'app', label: 'This app' },
  { value: 'tsyn', label: 'Hub and computers' },
] as const;

const nothingOpen: ReadonlySet<Library> = new Set();
const keyOf = ({ name, terms = '' }: Library) => `${name} ${terms}`;

function LibraryList({ libraries }: { readonly libraries: readonly Library[] }) {
  const [typed, setTyped] = useState('');
  const [open, setOpen] = useState(nothingOpen);
  const toggle = (library: Library) =>
    setOpen((before) => {
      const next = new Set(before);
      if (!next.delete(library)) next.add(library);
      return next;
    });

  if (libraries.length === 0) {
    return (
      <EmptyState
        title="No list in this app"
        message="A test build brings none. THIRD_PARTY.md in the source names the libraries."
      />
    );
  }
  return (
    <YStack flex={1} minH={0}>
      <PageColumn kind="text" pb="$2">
        <XStack>
          <SearchField label="Find a library or a license" value={typed} onChange={setTyped} />
        </XStack>
      </PageColumn>
      <FlatList
        testID="libraries"
        data={withWords(libraries, typed)}
        extraData={open}
        keyExtractor={keyOf}
        renderItem={({ item }) => (
          <LibraryRow library={item} open={open.has(item)} onToggle={toggle} />
        )}
        initialNumToRender={16}
        windowSize={11}
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={{ ...columnStyle('text'), paddingBottom: spaceBelow }}
        ListEmptyComponent={
          <Text role="status" px="$1" pt="$2" color="$textMuted">
            No library has this in its name or its license.
          </Text>
        }
      />
    </YStack>
  );
}

function LicensesOf({ program }: { readonly program: Program }) {
  const query = useLicenses(program);
  if (program === 'tsyn' && isMissing(query.error)) {
    return (
      <EmptyState
        title="The hub needs an update"
        message="It runs an older version of tsynapse, which does not hand out its licenses."
      />
    );
  }
  return (
    <QueryView query={query} loading="Loading the licenses…" failed="Could not load the licenses">
      {(libraries) => <LibraryList libraries={libraries} />}
    </QueryView>
  );
}

export function LicensesScreen() {
  const [program, setProgram] = useState<Program>('app');
  return (
    <View flex={1} bg="$background">
      <PageColumn kind="text" pt={pageEdge} pb="$3">
        <ChoiceGroup
          label="The libraries inside"
          choices={programs}
          selected={program}
          onSelect={setProgram}
        />
      </PageColumn>
      <LicensesOf key={program} program={program} />
    </View>
  );
}
