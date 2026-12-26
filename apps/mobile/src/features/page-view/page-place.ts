import { apiUrl } from '@tsynapse/api';

export type PagePlace =
  `/agent-pages/${string}` | `/agent-attachments/${string}/page` | `/files/${string}/page`;

const addressOf = (hubUrl: string, place: PagePlace, what: 'view' | 'document') =>
  `${apiUrl(hubUrl)}${place}/${what}`;

export const viewAddress = (hubUrl: string, place: PagePlace) => addressOf(hubUrl, place, 'view');

export const framedAddress = (hubUrl: string, place: PagePlace) =>
  `${viewAddress(hubUrl, place)}?replies=true`;

export function staysInPage(target: string, hubUrl: string, place: PagePlace): boolean {
  if (target === 'about:blank' || target === 'about:srcdoc') return true;
  const [address] = target.split(/[?#]/, 1);
  return (
    address === addressOf(hubUrl, place, 'view') || address === addressOf(hubUrl, place, 'document')
  );
}
