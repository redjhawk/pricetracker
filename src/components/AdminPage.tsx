import { useCallback, useEffect, useRef, useState } from "react";
import {
  Button,
  InlineLoading,
  InlineNotification,
  Modal,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableHeader,
  TableRow,
  TableToolbar,
  TableToolbarContent,
  TextInput,
} from "@carbon/react";
import { Add } from "@carbon/icons-react";
import { createUser, endUserSessions, listUsers, removeUser, resetUserPassword, type UserSummary } from "../api/auth";
import { ApiError, failureMessage } from "../api/client";
import AccountNotice, { type Notice } from "./AccountNotice";
import TemporaryPasswordModal, { type TemporaryPasswordShown } from "./TemporaryPasswordModal";

const dateTime = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : "The server could not be reached.";
}

function isUserNotFound(error: unknown) {
  return error instanceof ApiError && error.code === "USER_NOT_FOUND";
}

// The last confirmation stays in state once closed, so the closing dialog keeps its text.
type Confirmation = { kind: "reset" | "remove"; username: string; open: boolean };

export default function AdminPage() {
  const [users, setUsers] = useState<UserSummary[]>([]);
  const [loading, setLoading] = useState(true);
  const [listError, setListError] = useState("");
  const [addOpen, setAddOpen] = useState(false);
  const [username, setUsername] = useState("");
  const [usernameError, setUsernameError] = useState("");
  const [addError, setAddError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [shown, setShown] = useState<TemporaryPasswordShown | null>(null);
  const [confirm, setConfirm] = useState<Confirmation | null>(null);
  const [busy, setBusy] = useState(false);
  const [actionError, setActionError] = useState("");
  const [endingSessionsOf, setEndingSessionsOf] = useState<string | null>(null);
  const [notice, setNotice] = useState<Notice | null>(null);
  const busyRef = useRef(false);
  const usernameRef = useRef<HTMLInputElement>(null);

  const refresh = useCallback(async () => {
    try {
      setUsers(await listUsers());
      setListError("");
    } catch (error) {
      setListError(errorMessage(error));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  // Focus the invalid field once it is rendered with its error and enabled again.
  useEffect(() => {
    if (!submitting && usernameError) usernameRef.current?.focus();
  }, [submitting, usernameError]);

  function closeAdd() {
    if (submitting) return;
    setAddOpen(false);
    setUsername("");
    setUsernameError("");
    setAddError("");
  }

  async function submitAdd() {
    if (submitting) return;
    setSubmitting(true);
    setUsernameError("");
    setAddError("");
    try {
      const result = await createUser(username.trim());
      setSubmitting(false);
      setAddOpen(false);
      setUsername("");
      setShown({ heading: "User added", username: result.user.username, password: result.temporaryPassword });
      await refresh();
    } catch (error) {
      setSubmitting(false);
      const code = error instanceof ApiError ? error.code : "";
      if (code === "INVALID_USERNAME" || code === "USERNAME_TAKEN") {
        setUsernameError(errorMessage(error));
      } else {
        setAddError(failureMessage(error));
      }
    }
  }

  function openConfirmation(kind: Confirmation["kind"], target: string) {
    setActionError("");
    setConfirm({ kind, username: target, open: true });
  }

  function hideConfirmation() {
    setConfirm((current) => current && { ...current, open: false });
  }

  function closeConfirmation() {
    if (busyRef.current) return;
    hideConfirmation();
    setActionError("");
  }

  // Runs the confirmed reset or removal once; on failure the dialog stays open with the error.
  async function submitConfirmation() {
    if (!confirm?.open || busyRef.current) return;
    const target = confirm.username;
    busyRef.current = true;
    setBusy(true);
    setActionError("");
    try {
      if (confirm.kind === "reset") {
        const result = await resetUserPassword(target);
        setShown({ heading: "Password reset", username: result.user.username, password: result.temporaryPassword });
        void refresh();
      } else {
        await removeUser(target);
        setNotice({ kind: "success", title: `${target} was removed.` });
        await refresh();
      }
      hideConfirmation();
    } catch (error) {
      setActionError(failureMessage(error));
      if (isUserNotFound(error)) void refresh();
    } finally {
      busyRef.current = false;
      setBusy(false);
    }
  }

  async function endSessions(target: string) {
    if (busyRef.current) return;
    busyRef.current = true;
    setEndingSessionsOf(target);
    setNotice(null);
    try {
      await endUserSessions(target);
      setNotice({ kind: "success", title: `All sessions of ${target} have ended.` });
    } catch (error) {
      setNotice({ kind: "error", title: "Could not end sessions", subtitle: failureMessage(error) });
      if (isUserNotFound(error)) void refresh();
    } finally {
      busyRef.current = false;
      setEndingSessionsOf(null);
    }
  }

  const rowBusy = endingSessionsOf !== null;
  const resetting = confirm?.kind === "reset";

  return (
    <section aria-labelledby="users-heading">
      <div className="page-heading">
        <h1 id="users-heading">Users</h1>
      </div>
      <AccountNotice notice={notice} onClose={() => setNotice(null)} />
      {listError && (
        <div className="page-feedback">
          <InlineNotification kind="error" title="Could not load users" subtitle={listError} lowContrast className="detail-notification" />
          <Button kind="tertiary" size="sm" onClick={() => void refresh()}>Retry</Button>
        </div>
      )}
      <TableContainer className="responsive-table-container">
        <TableToolbar aria-label="Users toolbar">
          <TableToolbarContent>
            <Button renderIcon={Add} onClick={() => setAddOpen(true)}>Add user</Button>
          </TableToolbarContent>
        </TableToolbar>
        {loading ? (
          <div className="empty-state"><InlineLoading description="Loading users…" /></div>
        ) : !listError && users.length === 0 ? (
          <div className="empty-state">
            <p>No users yet. Adding the first user turns on login and gives them the existing items and settings.</p>
          </div>
        ) : (
          <Table size="lg" aria-label="Users" className="responsive-table">
            <TableHead>
              <TableRow>
                <TableHeader>Username</TableHeader>
                <TableHeader>Last login</TableHeader>
                <TableHeader>Temporary password</TableHeader>
                <TableHeader aria-hidden="true" />
              </TableRow>
            </TableHead>
            <TableBody>
              {users.map((user) => (
                <TableRow key={user.username}>
                  <TableCell data-label="Username">{user.username}</TableCell>
                  <TableCell data-label="Last login">{user.lastLoginAt ? dateTime.format(new Date(user.lastLoginAt)) : "Never"}</TableCell>
                  <TableCell data-label="Temporary password">{user.mustChangePassword ? "Yes" : "No"}</TableCell>
                  <TableCell>
                    <div className="row-actions account-actions">
                      <Button kind="tertiary" size="sm" disabled={rowBusy} onClick={() => openConfirmation("reset", user.username)}>
                        Reset password
                      </Button>
                      <Button kind="tertiary" size="sm" disabled={rowBusy} onClick={() => void endSessions(user.username)}>
                        {endingSessionsOf === user.username ? "Ending sessions…" : "End sessions"}
                      </Button>
                      <Button kind="danger--ghost" size="sm" disabled={rowBusy} onClick={() => openConfirmation("remove", user.username)}>
                        Remove
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </TableContainer>

      <Modal
        open={addOpen}
        modalHeading="Add user"
        primaryButtonText={submitting ? "Adding user…" : "Add user"}
        secondaryButtonText="Cancel"
        primaryButtonDisabled={submitting}
        onRequestSubmit={() => void submitAdd()}
        onRequestClose={closeAdd}
        size="sm"
      >
        {addError && (
          <InlineNotification kind="error" title="Could not add user" subtitle={addError} lowContrast className="modal-notification" />
        )}
        <TextInput
          id="add-user-username"
          ref={usernameRef}
          labelText="Username"
          helperText="3 to 32 letters, digits, dots, dashes or underscores"
          autoComplete="off"
          value={username}
          onChange={(event) => { setUsername(event.target.value); setUsernameError(""); }}
          disabled={submitting}
          invalid={Boolean(usernameError)}
          invalidText={usernameError}
        />
      </Modal>

      <Modal
        open={Boolean(confirm?.open)}
        danger={!resetting}
        modalHeading={resetting ? "Reset password" : "Remove user"}
        primaryButtonText={resetting ? (busy ? "Resetting…" : "Reset password") : (busy ? "Removing…" : "Remove")}
        secondaryButtonText="Cancel"
        primaryButtonDisabled={busy}
        onRequestSubmit={() => void submitConfirmation()}
        onRequestClose={closeConfirmation}
        selectorPrimaryFocus=".cds--btn--secondary"
        size="sm"
      >
        {actionError && (
          <InlineNotification
            kind="error"
            title={resetting ? "Could not reset password" : "Could not remove user"}
            subtitle={actionError}
            lowContrast
            hideCloseButton
            className="modal-notification"
          />
        )}
        {confirm && (
          <p className="delete-copy">
            {resetting
              ? `Reset the password of ${confirm.username}? Their current password stops working, all their sessions end, and they must choose a new password at their next login.`
              : `Remove ${confirm.username}? They can no longer log in, and their items with their price history and AI reviews, their Claude token and their LeBoncoin session are deleted. This cannot be undone.`}
          </p>
        )}
      </Modal>

      <TemporaryPasswordModal shown={shown} onDone={() => setShown(null)} />
    </section>
  );
}
