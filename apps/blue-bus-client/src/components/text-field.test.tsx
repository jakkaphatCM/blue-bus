// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { TextField } from "./text-field";

afterEach(cleanup);

describe("TextField suffix", () => {
  it("pads the input's end only when a suffix is given", () => {
    render(<TextField id="a" field="a" label="A" suffix={<button type="button">x</button>} />);
    expect(screen.getByLabelText("A").className).toContain("pe-20");
    cleanup();
    render(<TextField id="b" field="b" label="B" />);
    expect(screen.getByLabelText("B").className).not.toContain("pe-20");
  });
});
