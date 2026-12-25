// The first page for someone with a temporary password; nothing else works until they replace it.

import { Gate } from "@/components/gate";
import { PasswordForm } from "@/components/password-form";
import { SignOut } from "@/components/sign-out";

export const ChoosePassword = () => (
  <Gate
    title="Choose your own password"
    about="You signed in with a temporary one. Only you will know the new one."
    action={<SignOut />}
    wide
  >
    <PasswordForm temporary />
  </Gate>
);
