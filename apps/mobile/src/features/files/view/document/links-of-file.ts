import { PDFLinkService, type EventBus } from 'pdfjs-dist/legacy/web/pdf_viewer.mjs';

type OnLink = (address: string) => void;

export class LinksOfFile extends PDFLinkService {
  readonly #onLink: OnLink;

  constructor(eventBus: EventBus, onLink: OnLink) {
    super({ eventBus });
    this.#onLink = onLink;
  }

  override addLinkAttributes(link: HTMLAnchorElement, address: string) {
    link.href = '#';
    link.title = address;
    link.onclick = () => {
      this.#onLink(address);
      return false;
    };
  }
}
