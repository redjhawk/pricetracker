import { InlineNotification } from "@carbon/react";

export interface Notice {
  kind: "success" | "error";
  title: string;
  subtitle?: string;
}

// AccountNotice shows the closable result of an account action above the page content.
export default function AccountNotice({ notice, onClose }: { notice: Notice | null; onClose: () => void }) {
  if (!notice) return null;
  return (
    <InlineNotification
      kind={notice.kind}
      title={notice.title}
      subtitle={notice.subtitle}
      lowContrast
      className="detail-notification"
      onCloseButtonClick={onClose}
    />
  );
}
