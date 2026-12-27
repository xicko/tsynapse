type Shown = { readonly parent: Shown | null; readonly props: Readonly<Record<string, unknown>> };

export function regionAround(shown: Shown | null): unknown {
  let part = shown;
  while (part && part.props['accessibilityLiveRegion'] === undefined) part = part.parent;
  return part?.props['accessibilityLiveRegion'];
}
