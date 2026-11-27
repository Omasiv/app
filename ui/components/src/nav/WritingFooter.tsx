import type { ReactNode } from "react";

/** Floating status and actions anchored to the bottom of a writing surface. */
export function WritingFooter({
  status,
  leading,
  children,
}: {
  status: ReactNode;
  leading?: ReactNode;
  children: ReactNode;
}) {
  return (
    <div className="pr-writing-footer">
      {leading}
      <span className="pr-writing-status" role="status">
        {status}
      </span>
      <span className="pr-writing-spacer" />
      <div className="pr-writing-actions">{children}</div>
    </div>
  );
}
