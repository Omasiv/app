/** An image the app's media dialog hands to the editor. */
export interface ImageChoice {
  /** The file name, used for alt text when there is none. */
  name: string;
  /** The address to put in the Markdown. */
  url: string;
  /** Alt text to start from; absent = taken from the name. */
  alt?: string;
}

/** What the media dialog can do for the editor that opened it. */
export interface MediaPickerApi {
  attachment?: boolean;
  /** Puts the image in the text at the cursor. */
  insert(choice: ImageChoice): void;
  /** Opens the computer's file picker instead. */
  upload(): void;
}

/** Alt text from a file name: no extension, no brackets. */
export const altFromName = (name: string) => name.replace(/\.[^.]*$/, "").replace(/[[\]]/g, "");
