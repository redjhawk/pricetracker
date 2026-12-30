import { CodeSnippet, Modal } from "@carbon/react";

export interface TemporaryPasswordShown {
  heading: "User added" | "Password reset";
  username: string;
  password: string;
}

interface Props {
  shown: TemporaryPasswordShown | null;
  onDone: () => void;
}

// TemporaryPasswordModal shows a generated temporary password once (FR-ACCOUNT-011, -012).
// The password lives only in the parent's state, which onDone clears.
export default function TemporaryPasswordModal({ shown, onDone }: Props) {
  const login = shown?.heading === "User added" ? "the first login" : "the next login";
  return (
    <Modal
      open={shown !== null}
      modalHeading={shown?.heading ?? ""}
      primaryButtonText="Done"
      onRequestSubmit={onDone}
      onRequestClose={onDone}
      size="sm"
    >
      {shown && (
        <>
          <dl className="information-list temporary-password-list">
            <dt>Username</dt>
            <dd>{shown.username}</dd>
            <dt>Temporary password</dt>
            <dd>
              <CodeSnippet type="single" className="temporary-password" aria-label="Temporary password" feedback="Copied">
                {shown.password}
              </CodeSnippet>
            </dd>
          </dl>
          <p>
            Give this temporary password to {shown.username}. It is shown only once; {shown.username} must choose a new password at {login}.
          </p>
        </>
      )}
    </Modal>
  );
}
