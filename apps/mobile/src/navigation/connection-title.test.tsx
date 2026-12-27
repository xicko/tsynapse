import { act, screen } from '@testing-library/react-native';
import { useQuery } from '@tanstack/react-query';
import { Text } from 'tamagui';

import { ConnectionWatch } from '@/events/connection-watch';
import { PageIsShown } from '@/events/shown-age';
import { QueryView } from '@/queries/query-view';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { ConnectionTitle } from './connection-title';

const hub = installFakeHub();
const wait = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));
const at = (hours: number, minutes: number) => new Date(2026, 5, 10, hours, minutes).getTime();

beforeEach(() => jest.useFakeTimers({ now: at(12, 30) }));
afterEach(() => jest.useRealTimers());

function Part({ name, updatedAt }: { readonly name: string; readonly updatedAt: number }) {
  const query = useQuery({
    queryKey: [name],
    queryFn: () => name,
    initialData: name,
    initialDataUpdatedAt: updatedAt,
    staleTime: Infinity,
  });
  return (
    <QueryView query={query} loading="" failed="">
      {(text) => <Text>{text}</Text>}
    </QueryView>
  );
}

test('a page tells once how old its oldest part is, and hidden pages do not count', async () => {
  renderWithHub(
    hub,
    <ConnectionWatch>
      <ConnectionTitle>Computers</ConnectionTitle>
      <Part name="list" updatedAt={at(12, 20)} />
      <Part name="details" updatedAt={at(12, 10)} />
      <PageIsShown value={false}>
        <Part name="hidden" updatedAt={at(9, 0)} />
      </PageIsShown>
    </ConnectionWatch>,
  );
  await wait(3_000);
  expect(screen.queryByRole('button')).toBeNull();
  await wait(2_000);
  expect(screen.getByRole('button')).toHaveAccessibleName(
    'No connection · as of 12:10. Show what to do',
  );
  expect(screen.getByRole('heading')).toHaveTextContent('Computers');
});

test('with large letters the title and the line below it still fit into the header', async () => {
  renderWithHub(
    hub,
    <ConnectionWatch>
      <ConnectionTitle>Computers</ConnectionTitle>
    </ConnectionWatch>,
  );
  await wait(5_000);
  expect(screen.getByRole('heading')).toHaveProp('allowFontScaling', false);
  const line = screen.getByText('No connection', { includeHiddenElements: true });
  expect(line).toHaveProp('maxFontSizeMultiplier', 1.4);
});
