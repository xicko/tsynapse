import { createApi } from '@tsynapse/api';
import { MenuHost } from '@tsynapse/ui';
import { useState } from 'react';

import { createHubRoute } from '@/hub/hub-route';
import { HasKeyboard } from '@/navigation/details/side';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { installBrowserUploads, uploads } from '../testing/fake-browser-upload';

import { AttachArea } from './attach-area';
import { AttachButton } from './attach-button';
import { AttachedStrip } from './attached-strip';
import { useAttachmentStore } from './attachment-store';
import { useAttachments } from './use-attachments';

const mockHub = {
  hubUrl: 'http://hub.test',
  api: createApi({ hubUrl: 'http://hub.test' }),
  route: createHubRoute('http://hub.test'),
};
let mockFocused = true;

jest.mock('@/hub/hub-session', () => ({ useHub: () => mockHub }));
jest.mock('expo-router', () => ({ useIsFocused: () => mockFocused }));

installBrowserUploads();

type Size = { readonly width: number; readonly height: number };
const sizes = new Map<Blob, Size>();
const drawn: Size[] = [];
let addresses = new Map<string, Blob>();

function picture(name: string, type: string, size?: Size): File {
  const file = new File(['bytes'], name, { type });
  if (size) sizes.set(file, size);
  return file;
}

class FakeImage {
  src = '';
  private size: Size | undefined;
  decode() {
    const content = addresses.get(this.src);
    this.size = content && sizes.get(content);
    return this.size ? Promise.resolve() : Promise.reject(new Error('It cannot be decoded.'));
  }
  get naturalWidth() {
    return this.size?.width ?? 0;
  }
  get naturalHeight() {
    return this.size?.height ?? 0;
  }
}

const RealImage = globalThis.Image;

function Page() {
  const attachments = useAttachments('agent/1');
  const [isOver, setOver] = useState(false);
  return (
    <>
      <AttachArea draftName="agent/1">
        <div id="page" />
        <textarea id="field" />
        <output id="ready">{String(attachments.isUploaded)}</output>
        <AttachedStrip
          shown={attachments.shown}
          onRemove={attachments.remove}
          onTryAgain={attachments.tryAgain}
        />
        <AttachButton count={attachments.shown.length} onPicked={attachments.add} />
      </AttachArea>
      <div id="elsewhere" />
      <AttachArea draftName="question" onlyInside>
        <textarea id="question" />
      </AttachArea>
      <button id="cover" onClick={() => setOver(!isOver)} />
      {isOver ? <div role="dialog" /> : null}
      <MenuHost />
    </>
  );
}

const byId = (id: string) => document.getElementById(id) ?? document.body;
const labelled = (label: string) => document.querySelector<HTMLElement>(`[aria-label="${label}"]`);
const removable = () =>
  [...document.querySelectorAll('[aria-label^="Remove "]')].map((button) =>
    button.getAttribute('aria-label')?.replace('Remove ', ''),
  );
const said = () => document.querySelector('[role=status]')?.textContent;
const alert = () => document.querySelector('[role=alert]')?.textContent;
const isReady = () => byId('ready').textContent === 'true';

async function send(kind: string, on: Element, transfer: object) {
  const event = new Event(kind, { bubbles: true, cancelable: true });
  Object.assign(event, transfer);
  await doing(() => on.dispatchEvent(event));
  return event;
}
const items = (files: readonly File[]) =>
  files.map((file) => ({ kind: 'file', getAsFile: () => file, webkitGetAsEntry: () => null }));
const drag = (kind: string, on: Element, files: readonly File[] = [], types = ['Files']) =>
  send(kind, on, { dataTransfer: { types, items: items(files) } });
const paste = (on: Element, files: readonly File[], types = ['Files']) =>
  send('paste', on, { clipboardData: { types, files } });

const answer = (index: number, fields: object = {}) =>
  doing(() =>
    uploads[index]?.answer(201, {
      id: `id-${index}`,
      name: 'from-the-hub',
      mediaType: 'image/png',
      sizeBytes: 5,
      ...fields,
    }),
  );

const small = { width: 800, height: 600 };
let remove: () => Promise<void>;

beforeEach(async () => {
  localStorage.clear();
  mockFocused = true;
  drawn.length = 0;
  sizes.clear();
  addresses = new Map();
  let count = 0;
  Object.assign(URL, {
    createObjectURL: (content: Blob) => {
      count += 1;
      addresses.set(`blob:${count}`, content);
      return `blob:${count}`;
    },
    revokeObjectURL: () => undefined,
  });
  globalThis.Image = FakeImage as unknown as typeof Image;
  HTMLCanvasElement.prototype.toBlob = function (tell, type) {
    drawn.push({ width: this.width, height: this.height });
    tell(new Blob(['smaller'], { type: type ?? '' }));
  };
  useAttachmentStore.setState({ byDraft: {}, doing: {} });
  remove = await drawInBrowser(<Page />);
});

afterEach(async () => {
  await doing(() => uploads.forEach((upload) => upload.lose()));
  await remove();
  globalThis.Image = RealImage;
});

test('a screenshot is pasted into the field and goes to the hub', async () => {
  const pasted = await paste(byId('field'), [picture('image.png', 'image/png', small)]);
  expect(pasted.defaultPrevented).toBe(true);
  expect(removable()).toEqual([expect.stringMatching(/^Screenshot .+\.png$/)]);
  expect(isReady()).toBe(false);
  expect(new URL(uploads[0]?.url ?? '').pathname).toBe('/api/v1/agent-attachments');
  await doing(() => uploads[0]?.progress(3, 5));
  expect(document.querySelector('[role=progressbar]')?.getAttribute('aria-valuenow')).toBe('60');
  await answer(0);
  expect(isReady()).toBe(true);
  expect(document.querySelector('[role=progressbar]')).toBeNull();
});

test('what is pasted beside every field goes to the side with the keyboard', async () => {
  const file = picture('image.png', 'image/png', small);
  await remove();
  remove = await drawInBrowser(
    <HasKeyboard value={false}>
      <Page />
    </HasKeyboard>,
  );
  expect((await paste(document.body, [file])).defaultPrevented).toBe(false);
  expect((await paste(byId('field'), [file])).defaultPrevented).toBe(true);
  expect(removable()).toHaveLength(1);
});

test('text that is pasted stays text, also when a picture comes with it', async () => {
  const file = picture('image.png', 'image/png', small);
  expect((await paste(byId('field'), [file], ['text/plain', 'Files'])).defaultPrevented).toBe(
    false,
  );
  expect(removable()).toEqual([]);
});

test('files dropped on the page are added, and what lies outside does not take them', async () => {
  const file = picture('a.png', 'image/png', small);
  expect((await drag('dragover', byId('page'))).defaultPrevented).toBe(true);
  expect(said()).toBe('Drop to add it to your message');
  expect((await drag('drop', byId('page'), [file])).defaultPrevented).toBe(true);
  expect(said()).toBeUndefined();
  expect(removable()).toEqual(['a.png']);
  expect((await drag('drop', byId('elsewhere'), [file])).defaultPrevented).toBe(false);
  expect((await drag('dragover', byId('page'), [], ['text/plain'])).defaultPrevented).toBe(false);
  expect(removable()).toEqual(['a.png']);
});

test('a page that is covered or in the background takes nothing', async () => {
  const file = picture('a.png', 'image/png', small);
  await doing(() => byId('cover').click());
  expect((await paste(byId('page'), [file])).defaultPrevented).toBe(false);
  expect((await drag('drop', byId('page'), [file])).defaultPrevented).toBe(false);
  await doing(() => byId('cover').click());
  await remove();
  mockFocused = false;
  remove = await drawInBrowser(<Page />);
  expect((await paste(byId('page'), [file])).defaultPrevented).toBe(false);
  expect(removable()).toEqual([]);
});

test('a large photo is drawn smaller before it is sent', async () => {
  await drag('drop', byId('page'), [
    picture('IMG_1.jpeg', 'image/jpeg', { width: 4_000, height: 3_000 }),
  ]);
  expect(drawn).toEqual([{ width: 2_000, height: 1_500 }]);
  expect(uploads[0]?.content.type).toBe('image/jpeg');
  expect(uploads[0]?.content.size).toBe('smaller'.length);
  expect(removable()).toEqual(['IMG_1.jpg']);
});

test('HEIC that this browser cannot read says so and holds the message back', async () => {
  await drag('drop', byId('page'), [picture('IMG_2.HEIC', '')]);
  expect(alert()).toBe(
    'IMG_2.HEIC was not uploaded. This picture cannot be read here. Save it as JPEG or PNG and add that.',
  );
  expect(labelled('Upload IMG_2.HEIC again')).toBeNull();
  expect(isReady()).toBe(false);
  await doing(() => labelled('Remove IMG_2.HEIC')?.click());
  expect(isReady()).toBe(true);
  expect(uploads).toHaveLength(0);
});

test('a lost upload can be tried again, and one that is removed is stopped', async () => {
  await drag('drop', byId('page'), [picture('a.png', 'image/png', small)]);
  await doing(() => uploads[0]?.lose());
  expect(alert()).toBe('a.png was not uploaded. The hub did not get it.');
  await doing(() => labelled('Upload a.png again')?.click());
  expect(uploads).toHaveLength(2);
  await doing(() => labelled('Remove a.png')?.click());
  expect(uploads[1]?.isAborted).toBe(true);
  expect(isReady()).toBe(true);
});

test('what was not uploaded before the page was loaded again has to be added again', async () => {
  await drag('drop', byId('page'), [picture('a.png', 'image/png', small)]);
  await answer(0);
  await drag('drop', byId('page'), [picture('b.png', 'image/png', small)]);
  await doing(() => uploads[1]?.lose());
  const { dropUnknownCopies } = jest.requireActual<{
    dropUnknownCopies: (known: ReadonlySet<string>) => void;
  }>('./on-device/copies');
  dropUnknownCopies(new Set());
  await doing(() => useAttachmentStore.setState({ doing: {} }));
  expect(removable()).toEqual(['a.png', 'b.png']);
  expect(alert()).toBe('b.png was not uploaded. It is no longer here. Add it again.');
  const shown = document.querySelector('img')?.getAttribute('src');
  expect(shown).toBe('http://hub.test/api/v1/agent-attachments/id-0/content');
});

test('the button opens a menu, and the camera is only offered on a touch screen', async () => {
  await doing(() => labelled('Add pictures or files')?.click());
  const entries = [...document.querySelectorAll('[role=menuitem]')];
  expect(entries.map(({ textContent }) => textContent)).toEqual(['Photos', 'Files']);
  const opened: HTMLInputElement[] = [];
  const click = jest.spyOn(HTMLInputElement.prototype, 'click').mockImplementation(function (
    this: HTMLInputElement,
  ) {
    opened.push(this);
  });
  await doing(() => (entries[0] as HTMLElement).click());
  const [input] = opened;
  expect(input).toMatchObject({ type: 'file', accept: 'image/*', multiple: true });
  Object.defineProperty(input, 'files', { value: [picture('a.png', 'image/png', small)] });
  await doing(() => input?.dispatchEvent(new Event('change')));
  expect(removable()).toEqual(['a.png']);
  click.mockRestore();
});

test('what is pasted goes to the field in which somebody writes, and the box takes nothing else', async () => {
  const draftOf = (name: string) =>
    (useAttachmentStore.getState().byDraft[`http://hub.test/${name}`] ?? []).map(
      ({ name: file }) => file,
    );
  await paste(byId('question'), [picture('one.png', 'image/png', small)]);
  expect([draftOf('question'), draftOf('agent/1')]).toEqual([['one.png'], []]);
  await paste(byId('elsewhere'), [picture('two.png', 'image/png', small)]);
  expect([draftOf('question'), draftOf('agent/1')]).toEqual([['one.png'], ['two.png']]);
});
