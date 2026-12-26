import type { Span } from '../markdown/inline';

export type Look = {
  readonly isStrong?: boolean;
  readonly isEmphasis?: boolean;
  readonly isDeleted?: boolean;
};

export type Run = Look & { readonly text: string; readonly isCode: boolean };

export type RunGroup = {
  readonly target?: string;
  readonly device?: string;
  readonly page?: string;
  readonly runs: readonly Run[];
};

const added = {
  strong: { isStrong: true },
  emphasis: { isEmphasis: true },
  deleted: { isDeleted: true },
} as const satisfies Record<string, Look>;

function lookOf(kind: Span['kind']): Look {
  return kind === 'strong' || kind === 'emphasis' || kind === 'deleted' ? added[kind] : {};
}

function runsIn(spans: readonly Span[], look: Look): readonly Run[] {
  return spans.flatMap((span) => {
    if ('spans' in span) return runsIn(span.spans, { ...look, ...lookOf(span.kind) });
    return [{ ...look, text: span.text, isCode: span.kind === 'code' }];
  });
}

export function runGroups(spans: readonly Span[], look: Look = {}): readonly RunGroup[] {
  return spans.flatMap((span) => {
    if (span.kind === 'link') return [{ target: span.target, runs: runsIn(span.spans, look) }];
    if (span.kind === 'device') return [{ device: span.device, runs: runsIn(span.spans, look) }];
    if (span.kind === 'page') return [{ page: span.address, runs: runsIn(span.spans, look) }];
    if ('spans' in span) return runGroups(span.spans, { ...look, ...added[span.kind] });
    return [{ runs: runsIn([span], look) }];
  });
}

export function devicesIn(groups: readonly RunGroup[]): readonly string[] {
  return [...new Set(groups.flatMap(({ device }) => device ?? []))];
}
