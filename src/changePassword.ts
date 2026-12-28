import { useCallback, useRef, useState } from "react";
import { changePassword } from "./api/auth";
import { ApiError, failureMessage } from "./api/client";

export type PasswordField = "current" | "next" | "confirmation";

export type PasswordValues = Record<PasswordField, string>;

const emptyValues: PasswordValues = { current: "", next: "", confirmation: "" };

// The field that shows each refusal of POST /api/v1/auth/password (FR-ACCOUNT-005, -006).
const fieldOfCode: Record<string, PasswordField> = {
  PASSWORD_TOO_SHORT: "next",
  PASSWORD_TOO_LONG: "next",
  PASSWORD_UNCHANGED: "next",
  PASSWORD_MISMATCH: "confirmation",
  CURRENT_PASSWORD_INCORRECT: "current",
  LOGIN_LOCKED: "current",
  LOGIN_BUSY: "current",
};

// useChangePassword holds the change-password form shared by the dialog and the forced screen.
// The server checks every rule; its messages are shown on the field concerned.
export function useChangePassword(onChanged: () => void) {
  const [values, setValues] = useState<PasswordValues>(emptyValues);
  const [fieldErrors, setFieldErrors] = useState<Partial<PasswordValues>>({});
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const submittingRef = useRef(false);

  const setValue = useCallback((field: PasswordField, value: string) => {
    setValues((current) => ({ ...current, [field]: value }));
    setFieldErrors((current) => ({ ...current, [field]: undefined }));
  }, []);

  const reset = useCallback(() => {
    setValues(emptyValues);
    setFieldErrors({});
    setError("");
  }, []);

  async function submit() {
    if (submittingRef.current) return;
    submittingRef.current = true;
    setSubmitting(true);
    setFieldErrors({});
    setError("");
    try {
      await changePassword(values.current, values.next, values.confirmation);
      submittingRef.current = false;
      setSubmitting(false);
      reset();
      onChanged();
    } catch (cause) {
      submittingRef.current = false;
      setSubmitting(false);
      const field = cause instanceof ApiError ? fieldOfCode[cause.code] : undefined;
      if (field) setFieldErrors({ [field]: cause instanceof Error ? cause.message : "" });
      else setError(failureMessage(cause));
    }
  }

  return { values, setValue, fieldErrors, error, submitting, submittingRef, submit, reset };
}
