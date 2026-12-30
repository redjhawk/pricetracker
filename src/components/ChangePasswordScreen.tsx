import type { FormEvent } from "react";
import { Button, Form, InlineNotification, Stack } from "@carbon/react";
import { useChangePassword } from "../changePassword";
import ChangePasswordFields from "./ChangePasswordFields";

interface Props {
  onLogout: () => void;
}

// ChangePasswordScreen is the only screen of an account with a temporary password (FR-ACCOUNT-008, -009).
export default function ChangePasswordScreen({ onLogout }: Props) {
  const form = useChangePassword(() => window.location.assign("/"));

  function submit(event: FormEvent) {
    event.preventDefault();
    void form.submit();
  }

  return (
    <main id="main-content" className="login-page">
      <Form className="login-form" onSubmit={submit} aria-labelledby="choose-password-heading">
        <Stack gap={6}>
          <h1 id="choose-password-heading">Choose your password</h1>
          <p>You logged in with a temporary password. Choose your own password to continue.</p>
          {form.error && (
            <InlineNotification kind="error" title="Could not change password" subtitle={form.error} lowContrast hideCloseButton />
          )}
          <ChangePasswordFields values={form.values} fieldErrors={form.fieldErrors} submitting={form.submitting} onChange={form.setValue} />
          <Button type="submit" disabled={form.submitting}>{form.submitting ? "Changing password…" : "Change password"}</Button>
          <Button kind="tertiary" onClick={onLogout} disabled={form.submitting}>Log out</Button>
        </Stack>
      </Form>
    </main>
  );
}
