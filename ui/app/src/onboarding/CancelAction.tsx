import { createContext, useContext } from "react";
import { Button } from "@omasiv/components";

/** What closes the add-site dialog; null on the first-run page, where there is nowhere to go. */
export const CancelContext = createContext<(() => void) | null>(null);

/** The dialog's Cancel, drawn at the end of a step's own Back row. Nothing outside the dialog. */
export function CancelAction() {
  const close = useContext(CancelContext);
  if (!close) return null;
  return (
    <span className="as-cancel">
      <Button variant="danger" onPress={close}>
        Cancel
      </Button>
    </span>
  );
}
