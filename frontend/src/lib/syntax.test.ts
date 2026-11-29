import { render } from "svelte/server";
import { describe, expect, it } from "vitest";
import Code from "./Code.svelte";
import {
  languageName,
  languages,
  markTokens,
  resolveLanguage,
  tokenize,
} from "./syntax";

describe("resolveLanguage", () => {
  it("keeps a bundled language and falls back to plain text otherwise", () => {
    expect(resolveLanguage("typescript")).toBe("typescript");
    expect(resolveLanguage("klingon")).toBe("");
    expect(resolveLanguage("")).toBe("");
  });

  it("names a bundled language and nothing else", () => {
    expect(languageName("typescript")).toBe("TypeScript");
    expect(languageName("klingon")).toBe("");
    expect(languageName("")).toBe("");
  });

  it("lists the bundled languages by name", () => {
    expect(languages.some((l) => l.id === "go")).toBe(true);
    const names = languages.map((l) => l.name);
    expect(names).toEqual([...names].sort((a, b) => a.localeCompare(b)));
  });
});

describe("tokenize", () => {
  it("returns null for an unknown language or none", async () => {
    expect(await tokenize("x = 1", "klingon")).toBeNull();
    expect(await tokenize("x = 1", "")).toBeNull();
  });

  it("keeps every line and its text, with a colour per theme", async () => {
    const code = "const a = 1;\nreturn a;";
    const lines = await tokenize(code, "typescript");
    expect(lines).not.toBeNull();
    expect(lines).toHaveLength(2);
    expect(lines?.map((l) => l.map((t) => t.text).join("")).join("\n")).toBe(
      code,
    );
    const style = lines?.[0][0].style ?? "";
    expect(style).toContain("--shiki-light:");
    expect(style).toContain("--shiki-dark:");
  });
});

describe("every offered language", () => {
  it("highlights a sample without failing and keeps its text", async () => {
    const sample = 'a = "x" + 1;\n// <b>{ ( [ #\n\tend';
    for (const l of languages) {
      const lines = await tokenize(sample, l.id);
      expect(
        lines?.map((line) => line.map((t) => t.text).join("")).join("\n"),
        l.id,
      ).toBe(sample);
    }
  }, 120_000);
});

describe("markTokens", () => {
  it("flags the matched pieces across tokens and lines", async () => {
    const code = "const alpha = 1;\nlet beta = alpha;";
    const lines = await tokenize(code, "typescript");
    const marked = markTokens(lines ?? [], code, "alp");
    expect(marked.map((l) => l.map((t) => t.text).join("")).join("\n")).toBe(
      code,
    );
    const hits = marked
      .flat()
      .filter((t) => t.match)
      .map((t) => t.text);
    expect(hits).toEqual(["alp", "alp"]);
  });
});

describe("markTokens with CRLF text", () => {
  it("marks a word on a later line of raw CRLF text", async () => {
    const code = "const one = 1;\r\nlet two = 2;\r\nreturn alpha;";
    const lines = await tokenize(code, "typescript");
    const marked = markTokens(lines ?? [], code, "alp");
    const hits = marked
      .flat()
      .filter((t) => t.match)
      .map((t) => t.text);
    expect(hits).toEqual(["alp"]);
    expect(marked[2].filter((t) => t.match)).toHaveLength(1);
    expect(marked.flat().some((t) => t.text.includes("\r"))).toBe(false);
  });
});

describe("Code", () => {
  it.each([
    ["<script>alert(1)</script>", "html"],
    ['<img src=x onerror="alert(1)">', "html"],
    ['const a = "<script>alert(1)</script>";', "typescript"],
  ])("renders %s as text, not markup", async (code, language) => {
    const lines = await tokenize(code, language);
    expect(lines).not.toBeNull();
    const { body } = render(Code, { props: { lines: lines ?? [] } });
    expect(body).not.toContain("<script");
    expect(body).not.toContain("<img");
    expect(body).toContain("&lt;");
  });
});
