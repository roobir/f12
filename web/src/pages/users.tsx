// The people who may sign in, and what they may do.
import { useState } from "react";
import { useMe, useUsers } from "@/api/queries";
import type { Handover, User } from "@/api/types";
import { AdminSignInCard } from "@/components/admin-sign-in";
import { Failure } from "@/components/form";
import { Loading, Page, Table } from "@/components/layout";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { AddUser, ChangeRole, HandOver } from "@/components/user-dialogs";
import { UserRow } from "@/components/user-row";

export function Users() {
  const { data, error } = useUsers();
  const me = useMe().data;
  const [adding, setAdding] = useState(false);
  const [changing, setChanging] = useState<User | null>(null);
  const [handover, setHandover] = useState<Handover | null>(null);
  if (!data) return error ? <Failure error={error} /> : <Loading />;
  return (
    <Page
      title="Users"
      action={
        <Button look="go" onClick={() => setAdding(true)}>
          Add user
        </Button>
      }
    >
      <Table head={["Name", "Role", "One-time codes", "Last sign-in", "Actions"]}>
        {data.map((user) => (
          <UserRow
            key={user.id}
            user={user}
            own={user.id === me?.id}
            onChangeRole={() => setChanging(user)}
            onReset={setHandover}
          />
        ))}
      </Table>
      <AdminSignInCard />
      <Dialog open={adding} onClose={() => setAdding(false)} title="Add a user">
        <AddUser
          onAdded={(made) => {
            setAdding(false);
            setHandover(made);
          }}
        />
      </Dialog>
      <Dialog open={changing !== null} onClose={() => setChanging(null)} title={`Role of ${changing?.name}`}>
        {changing && <ChangeRole user={changing} onChanged={() => setChanging(null)} />}
      </Dialog>
      <Dialog
        open={handover !== null}
        onClose={() => setHandover(null)}
        title={`Temporary password for ${handover?.name}`}
        description="This is the only time it is shown."
      >
        {handover && <HandOver handover={handover} onDone={() => setHandover(null)} />}
      </Dialog>
    </Page>
  );
}
