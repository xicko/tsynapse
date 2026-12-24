import { PlainText } from '../text/plain-text-view';

type LiveTextProps = { readonly live: boolean; readonly children: string };

export function LiveText({ live, children }: LiveTextProps) {
  return (
    <PlainText maxW="100%" aria-busy={live}>
      {children}
    </PlainText>
  );
}
