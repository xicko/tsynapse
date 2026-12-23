import type { File as HubFile } from '@tsynapse/api';
import { act, screen } from '@testing-library/react-native';

import { useSelection } from '@/selection/use-selection';
import { installFakeHub } from '@/testing/fake-hub';
import { paintedText } from '@/testing/painted-text';
import { renderWithHub } from '@/testing/render-with-hub';
import { useThemeStore } from '@/theme/theme-store';

import { FileListRow } from './file-list-row';
import { FileSpace } from './file-space';
import { contentOf } from './testing/content';
import { FakeFiles } from './testing/fake-files';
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

function OneFile({ file }: { readonly file: HubFile }) {
  const selection = useSelection([[file.id]]);
  return (
    <FileListRow
      file={file}
      now={now}
      shown={undefined}
      selection={selection}
      selectionActions={[]}
    />
  );
}

afterEach(() => act(() => useThemeStore.setState({ theme: 'dark' })));

test.each([
  ['dark', '#171717'],
  ['light', '#ffffff'],
] as const)('every text of the screen is readable in the %s theme', async (theme, background) => {
  act(() => useThemeStore.setState({ theme }));
  const expiresAt = new Date(now + 90_000).toISOString();
  const file = new FakeFiles(hub).store('soon.txt', contentOf(1), { expiresAt });
  renderWithHub(
    hub,
    <>
      <FileSpace />
      <OneFile file={file} />
      {phases.map((phase) => (
        <TransferRow key={phase.name} transfer={transferIn(phase)} now={now} />
      ))}
    </>,
  );
  await screen.findByText('10 GB free of 100 GB');
  const texts = paintedText(background);
  expect(texts.map(({ text }) => text)).toEqual(
    expect.arrayContaining(['1 min left', 'Uploading, 5 B of 10 B', 'The hub is full.']),
  );
  expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
});
