import { checkSameFile } from './check-source';
import { isHandedOver } from './hand-over';
import { arrivesDirectly, type SendDirect } from './send-direct';
import { sendUpload } from './send-upload';

export async function sendFile(options: SendDirect): Promise<void> {
  const { source, record, save } = options;
  if (source && record().unchecked) await checkSameFile(options, source);
  if (await isHandedOver(options)) return;
  const { recipientId, way } = record();
  if (recipientId !== undefined && way !== 'hub') {
    if (await arrivesDirectly(options)) return;
    save({ way: 'hub', doneBytes: 0 });
  }
  await sendUpload(options);
}
