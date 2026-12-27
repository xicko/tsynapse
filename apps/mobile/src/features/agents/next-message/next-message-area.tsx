import { createContext, use, useState, type ReactNode } from 'react';

import { createOffer } from './offer';

const Offer = createContext(createOffer());

export const useOffer = () => use(Offer);

export function NextMessageArea({ children }: { readonly children: ReactNode }) {
  const [offer] = useState(createOffer);
  return <Offer value={offer}>{children}</Offer>;
}
