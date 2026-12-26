import { confirm } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';

import { guards, type Guard } from '@/changes/guards';
import { useHiddenStore } from '@/changes/hidden-store';

type Sent = { readonly method: string; readonly path: string };

const patternOf = (path: string) => new RegExp(`^${path.replace(/\{[^}]+\}/g, '[^/]+')}$`);

const known = Object.entries(guards).map(([route, guard]) => ({
  route,
  guard,
  pattern: patternOf(route),
}));

const lastAskedOfStandIn = (): unknown =>
  jest.isMockFunction(confirm) ? confirm.mock.lastCall : undefined;

export class GuardWatch {
  private readonly given = new Set<Guard>();
  private missed: string[] = [];
  private askedBefore: unknown;
  private stop: () => void = () => undefined;

  begin() {
    this.given.clear();
    this.missed = [];
    this.askedBefore = lastAskedOfStandIn();
    const actual = SheetManager.hide.bind(SheetManager);
    const watched = jest.spyOn(SheetManager, 'hide').mockImplementation((id, options) => {
      if (id === 'confirm-sheet' && options?.payload) this.given.add('question');
      return actual(id, options);
    });
    const unsubscribe = useHiddenStore.subscribe(({ hidden }) => {
      if (hidden.length > 0) this.given.add('undo');
    });
    this.stop = () => {
      watched.mockRestore();
      unsubscribe();
    };
  }

  look({ method, path }: Sent) {
    const asked = lastAskedOfStandIn();
    if (asked !== undefined && asked !== this.askedBefore) this.given.add('question');
    const found = known.find(({ pattern }) => pattern.test(`${method} ${path}`));
    if (!found || typeof found.guard !== 'string' || this.given.has(found.guard)) return;
    this.missed.push(`${found.route} was sent without its ${found.guard}`);
  }

  take(): readonly string[] {
    const { missed } = this;
    this.missed = [];
    return missed;
  }

  end(): readonly string[] {
    this.stop();
    return this.take();
  }
}
