import {
  AnnotationEditorType,
  AnnotationMode,
  getDocument,
  PDFDataRangeTransport,
  TouchManager,
} from 'pdfjs-dist/legacy/build/pdf.mjs';
import 'pdfjs-dist/legacy/build/pdf.worker.mjs';
import { EventBus, PDFLinkService, PDFViewer } from 'pdfjs-dist/legacy/web/pdf_viewer.mjs';

import { decodeBase64 } from '@/features/terminals/connection/bytes';

import type { ReaderProblem, ReaderViewProps } from './reader-types';

const partSize = 256 * 1024;
const mostPixels = 5_242_880;
const fitted = 'page-width';
const closest = 8;
const closerByTaps = 2.5;
const sharpAfter = 300;

type Point = readonly [number, number];
type Read = ReaderViewProps['readPart'];

class PartsOfFile extends PDFDataRangeTransport {
  readonly #read: Read;
  readonly #onLost: () => void;

  constructor(sizeBytes: number, read: Read, onLost: () => void) {
    super(sizeBytes, null);
    this.#read = read;
    this.#onLost = onLost;
  }

  override requestDataRange(begin: number, end: number) {
    void this.#read(begin, end).then(
      (part) => this.onDataRange(begin, decodeBase64(part)),
      this.#onLost,
    );
  }
}

type Reading = Omit<ReaderViewProps, 'dom' | 'label' | 'background'>;

export function createReader(container: HTMLDivElement, pages: HTMLDivElement, reading: Reading) {
  const ended = new AbortController();
  const { signal } = ended;
  const eventBus = new EventBus();
  const linkService = new PDFLinkService({ eventBus });
  const viewer = new PDFViewer({
    container,
    viewer: pages,
    eventBus,
    linkService,
    annotationMode: AnnotationMode.ENABLE,
    annotationEditorMode: AnnotationEditorType.DISABLE,
    enableSelectionRendering: false,
    maxCanvasPixels: mostPixels,
    removePageBorders: true,
  });
  linkService.setViewer(viewer);

  const loading = getDocument({
    range: new PartsOfFile(reading.sizeBytes, reading.readPart, () => fail('unreachable')),
    rangeChunkSize: partSize,
    disableStream: true,
    disableAutoFetch: true,
    useWorkerFetch: false,
    BinaryDataFactory: class {
      fetch = async ({ filename }: { readonly filename: string }) =>
        decodeBase64(await reading.readDecoder(filename));
    },
  });

  function dispose() {
    if (signal.aborted) return;
    ended.abort();
    void loading.destroy();
  }

  function fail(problem: ReaderProblem) {
    if (signal.aborted) return;
    dispose();
    reading.onProblem(problem);
  }

  let widest = 1;
  let wanted = 1;
  const fit = () => void (viewer.currentScaleValue = fitted);
  const zoom = (scale: number, [x, y]: Point, drawingDelay: number) => {
    wanted = Math.min(Math.max(scale, widest), closest);
    viewer.updateScale({ scaleFactor: wanted / viewer.currentScale, origin: [x, y], drawingDelay });
  };

  eventBus.on('pagesinit', fit);
  eventBus.on('scalechanging', (change: { scale: number; presetValue?: string }) => {
    if (change.presetValue === fitted) widest = change.scale;
  });
  const tellPage = () => reading.onPage(viewer.currentPageNumber, viewer.pagesCount);
  eventBus.on('pagerendered', tellPage, { once: true });
  eventBus.on('pagechanging', tellPage);

  new TouchManager({
    container,
    signal,
    onPinchStart: () => void (wanted = viewer.currentScale),
    onPinching: (middle: Point, before: number, now: number) =>
      zoom((wanted * now) / before, middle, sharpAfter),
    onPinchEnd: () => {
      if (wanted === widest) fit();
    },
  });
  container.addEventListener(
    'dblclick',
    ({ clientX, clientY }) => {
      if (viewer.currentScale > widest) fit();
      else zoom(widest * closerByTaps, [clientX, clientY], 0);
    },
    { signal },
  );
  container.addEventListener(
    'click',
    (event) => {
      const link = event.target instanceof Element ? event.target.closest('a') : null;
      const address = link?.getAttribute('href');
      if (!address || address.startsWith('#')) return;
      event.preventDefault();
      reading.onLink(address);
    },
    { signal },
  );
  window.addEventListener(
    'resize',
    () => {
      if (viewer.currentScaleValue === fitted) fit();
      viewer.update();
    },
    { signal },
  );

  loading.onPassword = () => fail('locked');
  void loading.promise.then(
    (document) => {
      viewer.setDocument(document);
      linkService.setDocument(document);
    },
    () => fail('broken'),
  );
  return dispose;
}
