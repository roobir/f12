// How people tell their devices to trust F12's own authority.
import type { ReactNode } from "react";

const file = "f12-authority.crt";
const Do = ({ children }: { children: string }) => (
  <code className="my-1 block overflow-x-auto rounded-md bg-input px-3 py-2 text-[12.5px] whitespace-pre">
    {children}
  </code>
);

const systems: readonly (readonly [string, ReactNode])[] = [
  [
    "macOS",
    <>
      In the folder with the file, in Terminal. It asks for your password.
      <Do>{`sudo security add-trusted-cert -d -r trustRoot \\\n  -k /Library/Keychains/System.keychain ${file}`}</Do>
    </>,
  ],
  [
    "Windows",
    <>
      In the folder with the file, in a Terminal that runs as administrator:
      <Do>{`certutil -addstore -f Root ${file}`}</Do>
    </>,
  ],
  [
    "Linux",
    <>
      Debian and Ubuntu:
      <Do>{`sudo cp ${file} /usr/local/share/ca-certificates/\nsudo update-ca-certificates`}</Do>
      Fedora and Red Hat:
      <Do>{`sudo cp ${file} /etc/pki/ca-trust/source/anchors/\nsudo update-ca-trust`}</Do>
      Chrome and Firefox on Linux have their own lists: import it there too, as for Firefox below.
    </>,
  ],
  [
    "iPhone and iPad",
    <ol key="ios" className="list-decimal pl-5">
      <li>Send the file to the device, for example with AirDrop or by mail, and open it.</li>
      <li>Settings shows “Profile Downloaded”. Open it and tap Install.</li>
      <li>
        Go to General &gt; About &gt; Certificate Trust Settings, at the very end, and switch it on. Without this step
        it does not count.
      </li>
    </ol>,
  ],
  [
    "Android",
    <>
      Copy the file to the device. In Settings, search for “CA certificate”, tap Install anyway and choose the file.
      Many apps other than browsers ignore such authorities.
    </>,
  ],
  [
    "Firefox",
    <>
      On Windows, macOS and Android it uses the list of the system. If it still warns: Settings &gt; Privacy &amp;
      Security &gt; View Certificates &gt; Authorities &gt; Import, and tick “Trust this CA to identify websites”.
    </>,
  ],
];

export const TrustSteps = () => (
  <div className="rounded-md border">
    {systems.map(([name, steps]) => (
      <details key={name} className="border-t first:border-t-0">
        <summary className="cursor-pointer px-3 py-2 font-medium">{name}</summary>
        <div className="px-3 pb-3 text-muted">{steps}</div>
      </details>
    ))}
  </div>
);
