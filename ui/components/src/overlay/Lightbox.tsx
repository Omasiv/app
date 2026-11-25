import type { ReactNode } from "react";
import { Dialog } from "./Dialog";

export interface LightboxProps {
  /** The picture's address; closed when empty. */
  src: string;
  alt?: string;
  /** A heading above the picture (the post's title). */
  heading?: ReactNode;
  /** Text under the picture (a comic's hover text). */
  caption?: ReactNode;
  onClose(): void;
}

/** A picture at the size of the window: press anywhere, or Escape, to close. */
export function Lightbox({ src, alt = "", heading, caption, onClose }: LightboxProps) {
  return (
    <Dialog
      open={src !== ""}
      onOpenChange={(o) => !o && onClose()}
      title={alt || (typeof heading === "string" ? heading : "Picture")}
      titleHidden
      size="full"
      padding="none"
    >
      <figure className="ctl-lightbox" onClick={onClose}>
        {heading && <figcaption className="ctl-lightbox-head">{heading}</figcaption>}
        <img src={src} alt={alt} />
        {caption && <figcaption>{caption}</figcaption>}
      </figure>
    </Dialog>
  );
}
