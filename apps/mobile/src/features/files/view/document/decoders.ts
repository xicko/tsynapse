import { Asset } from 'expo-asset';
import { File } from 'expo-file-system';
import jbig2 from 'pdfjs-dist/wasm/jbig2.wasm';
import openjpeg from 'pdfjs-dist/wasm/openjpeg.wasm';

const decoders: Readonly<Record<string, number>> = {
  'jbig2.wasm': jbig2,
  'openjpeg.wasm': openjpeg,
};

export async function readDecoder(name: string): Promise<string> {
  const decoder = decoders[name];
  if (decoder === undefined) throw new Error(`The app does not bring ${name}`);
  const asset = await Asset.fromModule(decoder).downloadAsync();
  return new File(asset.localUri ?? asset.uri).base64();
}
