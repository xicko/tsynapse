'use dom';

import 'pdfjs-dist/legacy/web/pdf_viewer.css';

import { useEffect, useEffectEvent, useRef } from 'react';

import { createReader } from './reader';
import type { ReaderViewProps } from './reader-types';

const onlyItself = [
  "default-src 'none'",
  "script-src file: 'unsafe-inline' 'wasm-unsafe-eval'",
  "style-src file: 'unsafe-inline'",
  'img-src blob: data:',
  'font-src blob: data:',
].join('; ');

function loadNothingElse() {
  const rule = document.createElement('meta');
  rule.httpEquiv = 'Content-Security-Policy';
  rule.content = onlyItself;
  document.head.append(rule);
}

export default function ReaderView({ label, background, ...reading }: ReaderViewProps) {
  const container = useRef<HTMLDivElement>(null);
  const pages = useRef<HTMLDivElement>(null);
  const read = useEffectEvent((around: HTMLDivElement, inside: HTMLDivElement) =>
    createReader(around, inside, reading),
  );

  useEffect(() => {
    if (!container.current || !pages.current) return undefined;
    if (!__DEV__) loadNothingElse();
    return read(container.current, pages.current);
  }, []);

  return (
    <div
      ref={container}
      role="document"
      aria-label={label}
      style={{
        position: 'absolute',
        inset: 0,
        overflow: 'auto',
        overscrollBehavior: 'none',
        touchAction: 'pan-x pan-y',
        background,
      }}
    >
      <div ref={pages} className="pdfViewer" />
    </div>
  );
}
