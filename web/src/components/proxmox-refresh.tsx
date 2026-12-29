// The command that brings an older Proxmox container to what a new one is. F12 cannot run it: it has no rights on Proxmox.
import { CopyButton } from "./copy-button";

const command =
  'bash -c "$(curl -fsSL https://github.com/roobir/f12/releases/latest/download/f12-lxc.sh)" f12-lxc refresh ID';

export const RefreshCommand = () => (
  <div className="mt-2 flex flex-wrap items-center gap-2">
    <code className="min-w-0 flex-1 basis-60 rounded-md border border-control bg-input px-3 py-1.5 break-words select-all">
      {command}
    </code>
    <CopyButton look="plain" text={command} label="Copy command" />
  </div>
);

/** For containers from before 0.1.5, which still have everything that the template of Proxmox brings. */
export const LooseHint = ({ hosts }: { hosts: string[] }) => (
  <div className="mt-3 rounded-md border bg-panel/40 px-4 py-3 text-[13px]">
    <p className="font-medium">More programs than F12 needs: {hosts.join(", ")}</p>
    <p className="mt-1 max-w-prose text-muted">
      The container still has an SSH server, a mail server, Python and more. They need updates too, and could help an
      intruder. This command makes a snapshot or a backup, updates everything, removes what F12 does not need, and goes
      back if a site stops answering. Programs that you installed there go too. Run it as root on the Proxmox host, with
      the number of the container in place of ID, and begin with the control host.
    </p>
    <RefreshCommand />
  </div>
);
