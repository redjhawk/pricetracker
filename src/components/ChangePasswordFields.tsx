import { useEffect, useRef } from "react";
import { PasswordInput } from "@carbon/react";
import type { PasswordField, PasswordValues } from "../changePassword";

interface Props {
  values: PasswordValues;
  fieldErrors: Partial<PasswordValues>;
  submitting: boolean;
  onChange: (field: PasswordField, value: string) => void;
}

const fields: { field: PasswordField; id: string; label: string; autoComplete: string; helper?: string }[] = [
  { field: "current", id: "change-password-current", label: "Current password", autoComplete: "current-password" },
  { field: "next", id: "change-password-new", label: "New password", autoComplete: "new-password", helper: "At least 12 characters" },
  { field: "confirmation", id: "change-password-confirmation", label: "Confirm new password", autoComplete: "new-password" },
];

// ChangePasswordFields renders the three password fields of FR-ACCOUNT-002 with their errors.
export default function ChangePasswordFields({ values, fieldErrors, submitting, onChange }: Props) {
  const refs = useRef<Record<PasswordField, HTMLInputElement | null>>({ current: null, next: null, confirmation: null });

  // After a refusal, focus the first invalid field once it is enabled again.
  useEffect(() => {
    if (submitting) return;
    const invalid = fields.find(({ field }) => fieldErrors[field]);
    if (invalid) refs.current[invalid.field]?.focus();
  }, [submitting, fieldErrors]);

  return (
    <>
      {fields.map(({ field, id, label, autoComplete, helper }) => (
        <PasswordInput
          key={field}
          id={id}
          ref={(element: HTMLInputElement | null) => { refs.current[field] = element; }}
          labelText={label}
          helperText={helper}
          autoComplete={autoComplete}
          value={values[field]}
          onChange={(event) => onChange(field, event.target.value)}
          disabled={submitting}
          invalid={Boolean(fieldErrors[field])}
          invalidText={fieldErrors[field]}
        />
      ))}
    </>
  );
}
