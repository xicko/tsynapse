import { judge, type Ending, type Seen, type Wish } from './wish';

export type WishState = { readonly wish?: Wish; readonly ending?: Ending };

const nothing: WishState = {};

export class WishKeeper {
  private state = nothing;
  private readonly listeners = new Set<() => void>();

  readonly subscribe = (listener: () => void) => {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  };

  readonly read = (): WishState => this.state;

  readonly forget = () => this.change(nothing);

  keep(wish: Wish) {
    this.change({ wish });
  }

  giveUp(since: number, text: string) {
    const { wish } = this.state;
    if (wish?.since === since) {
      this.change({ ending: { ids: wish.ids, tone: 'problem', text } });
    }
  }

  look(seen: Seen): boolean {
    const { wish } = this.state;
    if (!wish) {
      if (!seen.here) this.forget();
      return false;
    }
    const verdict = judge(wish, seen);
    if (verdict.does === 'wait') return false;
    if (verdict.does === 'arrive') this.keep({ ...wish, arrivedAt: seen.now });
    else if (verdict.does === 'stop') this.change({ ending: verdict.ending });
    else this.forget();
    return verdict.does === 'go';
  }

  private change(state: WishState) {
    if (state === this.state) return;
    this.state = state;
    for (const listener of this.listeners) listener();
  }
}
