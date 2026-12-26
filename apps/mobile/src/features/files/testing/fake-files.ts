import type {
  CreateUploadInputBody,
  FileDeletionInputBody,
  File as HubFile,
  FileArrival,
  FileGroup,
  Upload,
} from '@tsynapse/api';

import { json, problem, type FakeHub, type ReceivedRequest } from '@/testing/fake-hub';

import { contentOf, hashOf, joined } from './content';

type StoredUpload = {
  readonly id: string;
  readonly wanted: CreateUploadInputBody;
  readonly key: string | null;
  content: Uint8Array<ArrayBuffer>;
};

type InGroup = {
  readonly name: string;
  readonly folder?: string;
  readonly hasThumbnail?: boolean;
  readonly content?: Uint8Array<ArrayBuffer>;
};

type Interrupt = (request: ReceivedRequest) => Promise<Response | undefined> | Response | undefined;

const createdAt = '2026-01-02T03:04:05Z';
const maxChunkBytes = 64 << 20;
const reservedBytes = 1000 ** 3;

const lastPart = (path: string) => path.split('/').at(-1) ?? '';
const at = (offset: number) => ({ 'Upload-Offset': String(offset) });

export class FakeFiles {
  readonly uploads = new Map<string, StoredUpload>();
  readonly files = new Map<string, HubFile>();
  readonly contents = new Map<string, Uint8Array<ArrayBuffer>>();
  readonly chunks: { readonly offset: number; readonly length: number }[] = [];
  readonly ranges: string[] = [];
  arrivals: FileArrival[] = [];
  readonly groups = new Map<string, Pick<FileGroup, 'name' | 'count'> & Partial<FileGroup>>();
  knowsGroups = true;
  knowsAge = true;
  arrivalsPerPage = 50;
  availableBytes = 10 * 1000 ** 3;
  unfinishedBytes: number | undefined;
  undeliveredSeconds: number | undefined = 30 * 24 * 60 * 60;
  uploadLimit = maxChunkBytes;
  beforeCreate: Interrupt = () => undefined;
  afterCreate: Interrupt = () => undefined;
  beforeAppend: Interrupt = () => undefined;
  beforeRead: Interrupt = () => undefined;
  private count = 0;

  constructor(hub: FakeHub) {
    hub.respond('get', '/files', (request) => this.list(request));
    hub.respond('get', '/file-entries', (request) => this.listEntries(request));
    hub.respond('get', '/file-groups/{groupId}', ({ path }) => this.findGroup(lastPart(path)));
    hub.respond('post', '/file-deletions', ({ body }) =>
      this.removeAll(body as FileDeletionInputBody),
    );
    hub.respond('get', '/files/{fileId}', ({ path }) => this.find(lastPart(path)));
    hub.respond('delete', '/files/{fileId}', ({ path }) => this.remove(lastPart(path)));
    hub.respond('get', '/files/{fileId}/content', (request) => this.read(request));
    hub.respond('get', '/files/{fileId}/view', (request) => this.read(request));
    hub.respond('get', '/file-space', () =>
      json(200, {
        usedBytes: 0,
        freeBytes: this.availableBytes + reservedBytes,
        availableBytes: this.availableBytes,
        totalBytes: 100 * 1000 ** 3,
        unfinishedBytes: this.unfinishedBytes,
        undeliveredSeconds: this.undeliveredSeconds,
      }),
    );
    hub.respond('get', '/file-arrivals', (request) => this.listArrivals(request));
    hub.respond('delete', '/file-arrivals', () => {
      this.arrivals = [];
      return json(204, undefined);
    });
    hub.respond('post', '/uploads', (request) => this.create(request));
    hub.respond('get', '/uploads/{uploadId}', ({ path }) => this.findUpload(lastPart(path)));
    hub.respond('patch', '/uploads/{uploadId}', (request) => this.append(request));
    hub.respond('delete', '/uploads/{uploadId}', ({ path }) => this.cancel(lastPart(path)));
  }

  store(name: string, content: Uint8Array<ArrayBuffer>, details: Partial<HubFile> = {}): HubFile {
    this.count += 1;
    const file: HubFile = {
      id: `file-${this.count}`,
      deviceId: 'device-1',
      name,
      mediaType: 'application/octet-stream',
      sizeBytes: content.length,
      sha256: hashOf(content),
      createdAt,
      ...details,
    };
    this.files.set(file.id, file);
    this.contents.set(file.id, content);
    return file;
  }

  storeGroup(
    name: string,
    inside: readonly InGroup[],
    details: Partial<FileGroup> = {},
  ): FileGroup {
    this.count += 1;
    const id = `0198c1a2-0000-7000-8000-${String(this.count).padStart(12, '0')}`;
    this.groups.set(id, { name, count: inside.length, ...details });
    for (const { content = contentOf(1_000), ...file } of inside) {
      this.store(file.name, content, { ...file, groupId: id });
    }
    return this.describeGroup(id);
  }

  private describeGroup(id: string): FileGroup {
    const inside = [...this.files.values()].filter(({ groupId }) => groupId === id);
    return {
      id,
      name: '',
      count: 0,
      deviceId: 'device-1',
      arrived: inside.length,
      delivered: 0,
      sizeBytes: inside.reduce((sum, { sizeBytes }) => sum + sizeBytes, 0),
      createdAt,
      arrivedAt: createdAt,
      previews: inside.flatMap((file) => (file.hasThumbnail ? [file.id] : [])).slice(0, 4),
      ...this.groups.get(id),
    };
  }

  private findGroup(id: string): Response {
    if (!this.groups.has(id)) return problem(404, { detail: 'there is no such group' });
    return json(200, this.describeGroup(id));
  }

  private listEntries({ query }: ReceivedRequest): Response {
    if (!this.knowsGroups) return problem(404);
    const search = query.search ?? '';
    const groups = [...this.groups.keys()]
      .map((id) => this.describeGroup(id))
      .filter(({ name }) => name.includes(search))
      .map((group) => ({ group }));
    const files = [...this.files.values()]
      .filter(({ name, groupId }) => groupId === undefined && name.includes(search))
      .reverse()
      .map((file) => ({ file }));
    const items: readonly { file?: HubFile; group?: FileGroup }[] = [...groups, ...files];
    const sizeOf = ({ file, group }: (typeof items)[number]) => (file ?? group)?.sizeBytes ?? 0;
    if (query.order === 'oldest') {
      return this.knowsAge ? json(200, { items: [...items].reverse() }) : problem(422);
    }
    if (query.order !== 'size') return json(200, { items });
    return json(200, { items: [...items].sort((one, other) => sizeOf(other) - sizeOf(one)) });
  }

  private removeAll({ fileIds = [], groupIds = [] }: FileDeletionInputBody): Response {
    if (!this.knowsGroups) return problem(404);
    for (const { id, groupId = '' } of [...this.files.values()]) {
      if (fileIds.includes(id) || groupIds.includes(groupId)) this.files.delete(id);
    }
    for (const id of groupIds) this.groups.delete(id);
    return json(204, undefined);
  }

  arrive(name: string, details: Partial<FileArrival> = {}): void {
    this.count += 1;
    const arrival: FileArrival = {
      id: `arrival-${this.count}`,
      senderId: 'phone',
      recipientId: 'desk',
      name,
      sizeBytes: 1_000,
      way: 'direct',
      arrivedAt: createdAt,
      ...details,
    };
    this.arrivals = [arrival, ...this.arrivals];
  }

  onlyUpload(): StoredUpload {
    const [upload] = this.uploads.values();
    if (!upload || this.uploads.size > 1) throw new Error(`${this.uploads.size} uploads`);
    return upload;
  }

  receive(content: Uint8Array): void {
    const upload = this.onlyUpload();
    upload.content = joined([upload.content, content]);
  }

  private list({ query }: ReceivedRequest): Response {
    const items = [...this.files.values()].filter(
      ({ name, groupId }) =>
        name.includes(query.search ?? '') && (!query.groupId || groupId === query.groupId),
    );
    return json(200, { items: items.reverse() });
  }

  private listArrivals({ query }: ReceivedRequest): Response {
    const start = Number(query.cursor ?? 0);
    const end = start + this.arrivalsPerPage;
    const items = this.arrivals.slice(start, end);
    const nextCursor = end < this.arrivals.length ? String(end) : undefined;
    return json(200, { items, nextCursor });
  }

  private find(id: string): Response {
    const file = this.files.get(id);
    return file ? json(200, file) : problem(404, { detail: 'there is no such file' });
  }

  private remove(id: string): Response {
    if (!this.files.delete(id)) return problem(404, { detail: 'there is no such file' });
    return json(204, undefined);
  }

  private async read(request: ReceivedRequest): Promise<Response> {
    const range = request.headers.get('range') ?? '';
    this.ranges.push(range);
    const interrupted = await this.beforeRead(request);
    if (interrupted) return interrupted;
    const id = request.path.split('/').at(-2) ?? '';
    const file = this.files.get(id);
    const content = file && this.contents.get(id);
    if (!content) return problem(404, { detail: 'there is no such file' });
    const viewType = request.path.endsWith('/view') ? file.viewType : undefined;
    const [, start = '0', end = '0'] = /^bytes=(\d+)-(\d+)$/.exec(range) ?? [];
    return new Response(content.slice(Number(start), Number(end) + 1), {
      status: 206,
      headers: { 'content-type': viewType ?? 'application/octet-stream' },
    });
  }

  private async create(request: ReceivedRequest): Promise<Response> {
    const interrupted = await this.beforeCreate(request);
    if (interrupted) return interrupted;
    const key = request.headers.get('idempotency-key');
    const id = this.admit(request.body as CreateUploadInputBody, key);
    return (await this.afterCreate(request)) ?? this.findUpload(id);
  }

  private admit(wanted: CreateUploadInputBody, key: string | null): string {
    const known = [...this.uploads.values()].find((upload) => upload.key === key);
    if (key !== null && known) return known.id;
    this.count += 1;
    const id = `upload-${this.count}`;
    this.uploads.set(id, { id, wanted, key, content: new Uint8Array(0) });
    return id;
  }

  private findUpload(id: string): Response {
    const upload = this.uploads.get(id);
    if (!upload) return problem(404, { detail: 'there is no such upload' });
    const answer: Upload = {
      id,
      sizeBytes: upload.wanted.sizeBytes,
      receivedBytes: upload.content.length,
      maxChunkBytes: this.uploadLimit,
      expiresAt: new Date(Date.now() + 24 * 60 * 60 * 1_000).toISOString(),
    };
    return json(200, answer);
  }

  private async append(request: ReceivedRequest): Promise<Response> {
    const offset = Number(request.headers.get('upload-offset'));
    this.chunks.push({ offset, length: request.bytes.length });
    const interrupted = await this.beforeAppend(request);
    if (interrupted) return interrupted;
    const upload = this.uploads.get(lastPart(request.path));
    if (!upload) return problem(404, { detail: 'there is no such upload' });
    if (offset !== upload.content.length) return problem(409, {}, at(upload.content.length));
    upload.content = joined([upload.content, request.bytes]);
    const { sha256, sizeBytes } = upload.wanted;
    const complete = upload.content.length === sizeBytes;
    if (complete && sha256 !== undefined && sha256 !== hashOf(upload.content)) {
      this.uploads.delete(upload.id);
      return problem(422, { detail: 'the content does not match its SHA-256' });
    }
    return new Response(null, {
      status: 204,
      headers: {
        ...at(upload.content.length),
        'Upload-Status': complete ? 'complete' : 'incomplete',
      },
    });
  }

  private cancel(id: string): Response {
    const upload = this.uploads.get(id);
    if (!upload) return problem(404, { detail: 'there is no such upload' });
    if (upload.content.length === upload.wanted.sizeBytes) return problem(409, {});
    this.uploads.delete(id);
    return json(204, undefined);
  }
}
