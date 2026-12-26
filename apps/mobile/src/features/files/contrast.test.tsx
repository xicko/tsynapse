import { act, screen } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';

import { useSelection } from '@/selection/use-selection';
import { installFakeHub } from '@/testing/fake-hub';
import { paintedText } from '@/testing/painted-text';
import { renderWithHub } from '@/testing/render-with-hub';
import { useThemeStore } from '@/theme/theme-store';

import { EntryListRow } from './entry-list-row';
import { entryOfFile, groupEntryId, type StoredEntry } from './file-entries';
import { FileSpace } from './file-space';
import { contentOf } from './testing/content';
import { FakeFiles } from './testing/fake-files';
import { GroupRow } from './transfers/group-row';
import type { Phase, Transfer } from './transfers/transfer';
import { TransferRow } from './transfers/transfer-row';

const hub = installFakeHub();
const now = Date.now();

const phases: readonly Phase[] = [
  { name: 'moving' },
  { name: 'needs-file' },
  { name: 'stopped', problem: 'The hub is full.', remedy: 'continue' },
];

function transferIn(phase: Phase): Transfer {
  const place = { id: phase.name, hubUrl: hub.url, startedAt: now, paused: false };
  const record = {
    kind: 'upload',
    name: 'film.mp4',
    sizeBytes: 10,
    doneBytes: 5,
    ...place,
  } as const;
  return { phase, record };
}

function OneEntry({ entry }: { readonly entry: StoredEntry }) {
  const selection = useSelection([[entry.id]]);
  return (
    <EntryListRow
      entry={entry}
      now={now}
      shown={undefined}
      selection={selection}
      selectionActions={[]}
    />
  );
}

afterEach(() => act(() => useThemeStore.setState({ theme: 'dark' })));

test.each(['dark', 'light'] as const)('every text is readable in the %s theme', async (theme) => {
  const background = tamaguiConfig.themes[theme].background.val;
  act(() => useThemeStore.setState({ theme }));
  const expiresAt = new Date(now + 90_000).toISOString();
  const files = new FakeFiles(hub);
  const file = files.store('soon.txt', contentOf(1), { expiresAt });
  const group = files.storeGroup('Trip', [{ name: 'a.jpg' }], { count: 3 });
  renderWithHub(
    hub,
    <>
      <FileSpace onPress={() => undefined} />
      <OneEntry entry={entryOfFile(file)} />
      <OneEntry entry={{ id: groupEntryId(group.id), group }} />
      <GroupRow
        group={{ key: 'trip-0001', name: 'Album', count: 3, sizeBytes: 30 }}
        transfers={phases.map(transferIn)}
        bytesPerSecond={undefined}
        now={now}
        open={false}
        foldable
        onToggle={() => undefined}
      />
      {phases.map((phase) => (
        <TransferRow key={phase.name} transfer={transferIn(phase)} now={now} />
      ))}
    </>,
  );
  await screen.findByText('10 GB free of 100 GB');
  const texts = paintedText(background);
  expect(texts.map(({ text }) => text)).toEqual(
    expect.arrayContaining([
      '1 min left',
      'Uploading, 5 B of 10 B',
      'The hub is full.',
      '2 files need your help',
    ]),
  );
  expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
});
