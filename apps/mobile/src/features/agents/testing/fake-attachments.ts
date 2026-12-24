import type { AgentAttachment } from '@tsynapse/api';
import { Directory, File, Paths, type UploadOptions } from 'expo-file-system';

import { json, type FakeHub, type ReceivedRequest } from '@/testing/fake-hub';

import { pictureIn } from './drawn-picture';

const shown = /^image\/(png|jpeg|gif|webp)$/;

async function uploadToFakeHub(this: File, url: string, options: UploadOptions = {}) {
  const { headers = {}, onProgress, signal } = options;
  const content = await this.bytes();
  onProgress?.({ bytesSent: content.length / 2, totalBytes: content.length });
  const request = new Request(url, { method: 'POST', headers, body: content });
  const answer = await fetch(request, { signal: signal ?? null });
  return {
    body: await answer.text(),
    status: answer.status,
    headers: Object.fromEntries(answer.headers),
  };
}

export function attachmentOf(number: number, fields: Partial<AgentAttachment> = {}) {
  return {
    id: `0197b000-0000-7000-8000-${String(number).padStart(12, '0')}`,
    name: `photo-${number}.jpg`,
    mediaType: 'image/jpeg',
    sizeBytes: 1_000,
    ...fields,
  };
}

export function installFakeAttachments(hub: FakeHub) {
  const known: { received: AgentAttachment[]; contents: Map<string, Uint8Array> } = {
    received: [],
    contents: new Map(),
  };

  const receive = ({ query, bytes }: ReceivedRequest): Response => {
    const type = pictureIn(bytes)?.type ?? '';
    const attachment = attachmentOf(known.received.length + 1, {
      name: query['name'] ?? '',
      mediaType: shown.test(type) ? type : 'application/octet-stream',
      sizeBytes: bytes.length,
    });
    known.received.push(attachment);
    known.contents.set(attachment.id, bytes);
    return json(201, attachment);
  };

  beforeEach(() => {
    const copies = new Directory(Paths.cache, 'attachments');
    if (copies.exists) copies.delete();
    known.received = [];
    known.contents = new Map();
    hub.respond('post', '/agent-attachments', receive);
    jest.spyOn(File.prototype, 'upload').mockImplementation(uploadToFakeHub);
  });

  return { known, receive };
}
