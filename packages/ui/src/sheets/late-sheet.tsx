import { lazy, Suspense, type ComponentType, type ElementType } from 'react';

type SheetElement = Exclude<ElementType, string>;
type SheetProps = { readonly sheetId: string; readonly payload: unknown };
type LateSheet = { readonly load: () => Promise<unknown> };

export function lateSheet(load: () => Promise<SheetElement>) {
  const Loaded = lazy<ComponentType<SheetProps>>(async () => ({ default: await load() }));
  function Sheet(props: SheetProps) {
    return (
      <Suspense fallback={null}>
        <Loaded {...props} />
      </Suspense>
    );
  }
  return Object.assign(Sheet, { load });
}

export function isLate(sheet: ElementType): sheet is SheetElement & LateSheet {
  return typeof sheet !== 'string' && 'load' in sheet;
}
