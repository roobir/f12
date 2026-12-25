// The card for taking an installation, or a copy of it, to another F12.
import { useState } from "react";
import { useAllowed } from "@/lib/roles";
import { ExportBundle } from "./export-bundle";
import { ImportBundle } from "./import-bundle";
import { Card } from "./layout";
import { Button } from "./ui/button";
import { Dialog } from "./ui/dialog";

export function Transfer() {
  const [open, setOpen] = useState<"export" | "import" | null>(null);
  const close = () => setOpen(null);
  if (!useAllowed("admin")) return null;
  return (
    <Card title="Move or copy this installation">
      <p className="mb-4 max-w-prose text-muted">
        One encrypted file holds the sites and other settings as you see them here, including changes that are not live
        yet, the certificates with their keys, and the DNS account. Users, hosts and the history stay behind.
      </p>
      <div className="flex flex-wrap gap-2">
        <Button onClick={() => setOpen("export")}>Export</Button>
        <Button onClick={() => setOpen("import")}>Import</Button>
      </div>
      <Dialog open={open === "export"} onClose={close} title="Export this installation">
        <ExportBundle onDone={close} />
      </Dialog>
      <Dialog open={open === "import"} onClose={close} title="Import an installation">
        <ImportBundle onDone={close} />
      </Dialog>
    </Card>
  );
}
