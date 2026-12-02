import { expect, test } from "vitest";
import { fileToBase64 } from "../../src/content/media";
import { fileFromBase64 } from "../../src/media/mediaFacts";

// Review Focus 4: a file handed to the editor window and back must arrive byte for byte.
test("a file of several megabytes survives the base64 trip to the editor window and back", async () => {
  const bytes = new Uint8Array(3 * 1024 * 1024 + 7);
  for (let i = 0; i < bytes.length; i++) bytes[i] = (i * 31 + 7) & 0xff;
  const original = new File([bytes], "big.png", { type: "image/png" });

  const data = await fileToBase64(original);
  const back = fileFromBase64(data, "big.png", "image/png");

  expect(back.name).toBe("big.png");
  expect(back.type).toBe("image/png");
  expect(back.size).toBe(bytes.length);
  const round = new Uint8Array(await back.arrayBuffer());
  expect(round.every((b, i) => b === bytes[i])).toBe(true);
});
