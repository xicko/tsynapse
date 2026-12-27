import { waitFor } from '@testing-library/react-native';

import { useDraftStore } from '@/drafts/draft-store';
import { addToDraft } from '@/drafts/use-draft';
import { HubSessionProvider } from '@/hub/hub-session';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { renderInApp } from '@/testing/render-in-app';

import { UnsentAnswers } from './unsent-answers';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const appState = installFakeAppState();

beforeEach(resetPhone);

const draft = (name: string) => useDraftStore.getState().texts[`${hub.url}/${name}`];
const allTaken = () => waitFor(() => expect(phone.unsentAnswers).toEqual([]));

test('an answer that was not sent waits in the field where it was meant to go', async () => {
  addToDraft(hub.url, 'agent/one', 'Half a thought');
  phone.unsentAnswers = [
    { name: 'one/shade', text: 'run it again', sessionId: 'one' },
    { name: 'chat/n1/desk', text: 'on my way', chatWith: 'desk' },
    { name: 'chat/n2/', text: 'who is home?', chatWith: null },
  ];
  renderInApp(
    <HubSessionProvider hubUrl={hub.url}>
      <UnsentAnswers />
    </HubSessionProvider>,
  );
  await allTaken();
  expect(draft('agent/one')).toBe('Half a thought\nrun it again');
  expect(draft('chat/desk')).toBe('on my way');
  expect(draft('note')).toBe('who is home?');

  appState.change('background');
  phone.unsentAnswers = [{ name: 'one/shade', text: 'and push it', sessionId: 'one' }];
  appState.change('active');
  await allTaken();
  expect(draft('agent/one')).toBe('Half a thought\nrun it again\nand push it');
});
