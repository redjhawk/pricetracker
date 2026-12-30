import { useEffect, type RefObject } from "react";
import { InlineNotification, Modal } from "@carbon/react";
import { useChangePassword } from "../changePassword";
import ChangePasswordFields from "./ChangePasswordFields";

interface Props {
  open: boolean;
  onClose: () => void;
  onChanged: () => void;
  launcherButtonRef?: RefObject<HTMLButtonElement | null>;
}

// ChangePasswordModal is the Change password dialog of the header menu (FR-ACCOUNT-002..007).
export default function ChangePasswordModal({ open, onClose, onChanged, launcherButtonRef }: Props) {
  const form = useChangePassword(onChanged);
  const { reset, submittingRef } = form;

  // A closed dialog reopens with empty fields and no error.
  useEffect(() => {
    if (!open) reset();
  }, [open, reset]);

  // Escape closes on the first press whatever control has focus, as in SettingsModal (issue #414).
  useEffect(() => {
    if (!open) return;
    function handleEscape(event: globalThis.KeyboardEvent) {
      if (event.key !== "Escape" || submittingRef.current) return;
      event.preventDefault();
      onClose();
    }
    window.addEventListener("keydown", handleEscape, true);
    return () => window.removeEventListener("keydown", handleEscape, true);
  }, [open, onClose, submittingRef]);

  function close() {
    if (submittingRef.current) return;
    onClose();
  }

  return (
    <Modal
      open={open}
      modalHeading="Change password"
      primaryButtonText={form.submitting ? "Changing password…" : "Change password"}
      secondaryButtonText="Cancel"
      primaryButtonDisabled={form.submitting}
      onRequestSubmit={() => void form.submit()}
      onRequestClose={close}
      launcherButtonRef={launcherButtonRef}
      selectorPrimaryFocus="#change-password-current"
      size="sm"
    >
      {form.error && (
        <InlineNotification kind="error" title="Could not change password" subtitle={form.error} lowContrast className="modal-notification" />
      )}
      <ChangePasswordFields values={form.values} fieldErrors={form.fieldErrors} submitting={form.submitting} onChange={form.setValue} />
    </Modal>
  );
}
