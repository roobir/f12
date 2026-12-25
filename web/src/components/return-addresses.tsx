// The addresses to enter at a sign-in provider.
import { CopyButton } from "./copy-button";

export function ReturnAddresses({ addresses }: { addresses: string[] }) {
  if (addresses.length === 0) return null;
  return (
    <div className="mt-5 rounded-md border border-control bg-panel px-3 py-2.5">
      <p className="font-medium">Allow at the provider as redirect URI</p>
      <ul className="my-2 grid gap-1">
        {addresses.map((address) => (
          <li key={address}>
            <code className="break-all">{address}</code>
          </li>
        ))}
      </ul>
      {addresses.some((address) => address.includes("*")) && (
        <p className="mb-2 text-[13px] text-muted">
          Many providers accept no wildcard. Then enter the address of every host that people use.
        </p>
      )}
      <CopyButton text={addresses.join("\n")} label={addresses.length > 1 ? "Copy addresses" : "Copy address"} />
    </div>
  );
}
