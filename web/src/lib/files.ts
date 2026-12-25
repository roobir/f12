// Files between the browser and the API, which carries them as base64.

export const fromBase64 = (text: string): Uint8Array<ArrayBuffer> =>
  Uint8Array.from(atob(text), (char) => char.charCodeAt(0));

export async function toBase64(file: Blob): Promise<string> {
  let text = "";
  for (const byte of new Uint8Array(await file.arrayBuffer())) text += String.fromCharCode(byte);
  return btoa(text);
}

/** Offers the content as a download. */
export function save(content: Uint8Array<ArrayBuffer>, name: string) {
  const link = document.createElement("a");
  link.href = URL.createObjectURL(new Blob([content]));
  link.download = name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 60_000); // the browser still reads it for a moment
}

/** Offers text as a download. */
export const saveText = (text: string, name: string) => save(new TextEncoder().encode(text), name);

/** Reads a certificate file. Windows authorities often send the binary form, which is turned into text. */
export async function readCertificate(file: Blob): Promise<string> {
  const text = await file.text();
  if (text.includes("-----BEGIN")) return text;
  const lines = (await toBase64(file)).match(/.{1,64}/g) ?? [];
  return `-----BEGIN CERTIFICATE-----\n${lines.join("\n")}\n-----END CERTIFICATE-----\n`;
}
