// @vitest-environment node
import { ESLint } from "eslint";

const root = new URL("../../", import.meta.url).pathname.replace(/\/$/, "");
const lint = async (file: string, code: string) => {
  const [r] = await new ESLint({ cwd: root }).lintText(code, { filePath: `${root}/${file}` });
  return r.messages.filter((m) => m.ruleId === "no-restricted-imports");
};

describe("ESLint no-restricted-imports for web/src/mock (M10.1)", () => {
  it("fails on a mock import in a shipped screen", async () => {
    const m = await lint("src/screens/Fake.tsx", 'import { REPOS } from "../mock/data";\nexport const x = REPOS;\n');
    expect(m).toHaveLength(1);
    expect(m[0].message).toMatch(/mock/);
  });

  it("fails on a mock import in a shared component or lib", async () => {
    expect(await lint("src/components/Fake.tsx", 'import { person } from "../mock/data";\nexport const x = person;\n')).toHaveLength(1);
    expect(await lint("src/lib/fake.ts", 'import { ORG } from "../mock/data";\nexport const x = ORG;\n')).toHaveLength(1);
  });

  it("allows mock imports in tests, fixtures and the gallery", async () => {
    const code = 'import { REPOS } from "../mock/data";\nexport const x = REPOS;\n';
    expect(await lint("src/screens/Fake.test.tsx", code)).toHaveLength(0);
    expect(await lint("src/screens/fake.fixtures.ts", code)).toHaveLength(0);
    expect(await lint("src/gallery/Gallery.tsx", code)).toHaveLength(0);
  });
});
