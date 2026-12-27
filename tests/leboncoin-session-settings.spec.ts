import { expect, test, type BrowserContext, type Page } from "@playwright/test";

// Synthetic session values only; never real cookies.
const timestamp = "2026-10-03T08:00:00Z";
const item = {
  id: "leboncoin-one", title: "LeBoncoin bicycle", platform: "leboncoin",
  listingId: "1234567890", asin: null, marketplace: "leboncoin.fr",
  url: "https://www.leboncoin.fr/ad/velos/1234567890", thumbnailUrl: null,
  status: "active", latestPrice: { amountCents: 1299, currency: "EUR", timestamp },
  lastThreeDetections: [{ amountCents: 1299, currency: "EUR", timestamp }],
  secondHandOffer: null, lastAttempt: { result: "success", timestamp, message: null },
  nextCheckAt: null, addedAt: timestamp, purchaseGoal: "",
};
// Issue #265: the API returns whether each secret is saved and a hint (its last 4
// characters), never the secret itself.
const tokenT = "sk-ant-oat01-synthetic-token-wxyz"; // saved Claude token (hint wxyz)
const tokenU = "sk-ant-oat01-synthetic-new-uvst"; // new Claude token
const sessionN = "synthetic-renewed-or-new-n0p1"; // new LeBoncoin session
const noSession = {
  saved: false, hint: null as string | null, revision: 0, updatedAt: null as string | null,
  status: "none" as string, expiresAt: null as string | null, revokedAt: null as string | null,
  lastAttempt: null as { outcome: string; attemptedAt: string } | null,
};
// The saved session S ends with 9f3a.
const activeSession = { ...noSession, saved: true, hint: "9f3a" as string | null, revision: 7, updatedAt: timestamp, status: "active" };
const noClaudeToken = { saved: false, hint: null as string | null, updatedAt: null as string | null, lastRejectedAt: null as string | null };
const savedToken = { ...noClaudeToken, saved: true, hint: "wxyz", updatedAt: timestamp };
type Session = typeof noSession;
type Token = typeof noClaudeToken;
type PutReply = { status: number; json: unknown } | "echo";
type SaveBody = {
  leboncoinSession?: { value?: string; remove?: boolean; revision: number };
  claudeToken?: { value?: string; remove?: boolean };
};

const settingsPath = "/api/v1/settings/leboncoin-session";
const claudeTokenPath = "/api/v1/settings/claude-token";
const sessionChanged = { status: 409, json: { error: { code: "SESSION_CHANGED", message: "The LeBoncoin session changed after Settings was opened. Reopen Settings before saving." } } };
const serverFailure = { status: 500, json: { error: { code: "INTERNAL_ERROR", message: "The server could not complete the request." } } };
const invalidSession = { status: 400, json: { error: { code: "INVALID_SESSION", message: "No datadome cookie was found in the pasted text." } } };
const unexpectedRequests = new WeakMap<BrowserContext, string[]>();

// Issue #419: the session renewal API (API_SPECIFICATION.md, "LeBoncoin session renewal").
const renewalsPath = "/api/v1/settings/leboncoin-session/renewals";
const renewalId = "5f0c1a7e9b3d4c2e8a6b1d0f3c7e9a42";
// A 1 × 1 JPEG served as every frame.
const tinyJpeg = "/9j/4AAQSkZJRgABAQEASABIAAD/2wBDAP//////////////////////////////////////////////////////////////////////////////////////wgALCAABAAEBAREA/8QAFBABAAAAAAAAAAAAAAAAAAAAAP/aAAgBAQABPxA=";
type RenewalObject = {
  id: string; state: string; cause: string | null; message: string | null;
  remainingSeconds: number; frame: number; viewport: { width: number; height: number };
};
type RenewalEvent = { type: string; action?: string; x?: number; y?: number; deltaX?: number; deltaY?: number; key?: string; text?: string };

// The renewal object for a script entry: running frames are 1 before any input and 2 after it.
function renewalObject(state: { renewal: { inputs: unknown[]; viewport: { width: number; height: number } } }, entry: Partial<RenewalObject>): RenewalObject {
  const active = entry.state === "starting" || entry.state === "running";
  return {
    id: renewalId, cause: null, message: null, remainingSeconds: active ? 600 : 0,
    frame: entry.state === "running" ? (state.renewal.inputs.length > 0 ? 2 : 1) : 0,
    viewport: state.renewal.viewport, state: "starting", ...entry,
  };
}

test.afterEach(async ({ context }) => {
  expect(unexpectedRequests.get(context)).toEqual([]);
});

function extracted(value: string) {
  const match = value.match(/datadome=([^;\s]+)/);
  return match ? match[1] : value.trim();
}

function hintOf(value: string) {
  return value.length >= 16 ? value.slice(-4) : null;
}

async function mockApi(context: BrowserContext, session: Session = activeSession, token: Token = savedToken) {
  const state = {
    session: structuredClone(session),
    token: structuredClone(token),
    getError: false,
    getGate: Promise.resolve(),
    putGate: Promise.resolve(),
    putReplies: [] as PutReply[],
    listGate: Promise.resolve(),
    listError: false,
    gets: 0,
    puts: [] as SaveBody[],
    responses: [] as string[],
    unexpected: [] as string[],
    // Issue #419: the session renewal. Each poll takes the next script entry; the last one repeats.
    renewal: {
      starts: [] as unknown[],
      startReply: null as { status: number; json: unknown } | null,
      script: [{ state: "starting" }, { state: "running" }] as Partial<RenewalObject>[],
      inputs: [] as RenewalEvent[][],
      polls: 0,
      cancels: 0,
      frames: [] as string[],
      viewport: { width: 1024, height: 700 },
      renewedSession: null as Session | null,
    },
  };
  unexpectedRequests.set(context, state.unexpected);
  await context.route("**/*", async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    if (url.origin !== "http://127.0.0.1:4173") {
      await route.abort();
      return;
    }
    if (!url.pathname.startsWith("/api/")) {
      await route.continue();
      return;
    }
    const fulfill = (reply: { status?: number; json: unknown }) => {
      state.responses.push(JSON.stringify(reply.json));
      return route.fulfill(reply);
    };
    if (url.pathname === "/api/v1/auth/session") return fulfill({ json: { mode: "open", user: null } });
    // Issue #304: the add form and the details page load the existing purchase goals.
    if (url.pathname === "/api/v1/purchase-goals") return route.fulfill({ json: { purchaseGoals: [] } });
    const method = request.method();
    const path = url.pathname + url.search;
    if (url.pathname === renewalsPath || url.pathname.startsWith(`${renewalsPath}/`)) {
      const renewal = state.renewal;
      const tail = url.pathname.slice(renewalsPath.length);
      if (method === "POST" && tail === "") {
        const body = request.postData() ? request.postDataJSON() : {};
        renewal.starts.push(body);
        if (body?.viewport) renewal.viewport = body.viewport;
        if (renewal.startReply) return fulfill(renewal.startReply);
        return fulfill({ status: 202, json: { renewal: renewalObject(state, { state: "starting" }) } });
      }
      if (method === "GET" && tail === `/${renewalId}`) {
        renewal.polls += 1;
        const entry = renewal.script.length > 1 ? renewal.script.shift()! : renewal.script[0];
        if (entry.state === "renewed" && renewal.renewedSession) state.session = renewal.renewedSession;
        return fulfill({ json: { renewal: renewalObject(state, entry) } });
      }
      if (method === "GET" && tail === `/${renewalId}/frame`) {
        renewal.frames.push(url.search);
        return route.fulfill({ status: 200, contentType: "image/jpeg", body: Buffer.from(tinyJpeg, "base64") });
      }
      if (method === "POST" && tail === `/${renewalId}/input`) {
        renewal.inputs.push((request.postDataJSON() as { events: RenewalEvent[] }).events);
        return route.fulfill({ status: 204 });
      }
      if (method === "DELETE" && tail === `/${renewalId}`) {
        renewal.cancels += 1;
        return route.fulfill({ status: 204 });
      }
    }
    if (method === "GET" && path === "/api/v1/items") {
      await state.listGate;
      await fulfill(state.listError
        ? { status: 500, json: { error: { code: "TEST_FAILURE", message: "Fixture retrieval failed." } } }
        : { json: { items: [item] } });
    } else if (method === "GET" && path === `/api/v1/items/${item.id}`) {
      await fulfill({ json: { ...item, priceHistory: item.lastThreeDetections } });
    } else if (method === "GET" && path === settingsPath) {
      state.gets += 1;
      await state.getGate;
      await fulfill(state.getError ? serverFailure : { json: { session: state.session } });
    } else if (method === "GET" && path === claudeTokenPath) {
      await state.getGate;
      await fulfill(state.getError ? serverFailure : { json: { claudeToken: state.token } });
    } else if (method === "PUT" && path === "/api/v1/settings") {
      const body = request.postDataJSON() as SaveBody;
      state.puts.push(body);
      await state.putGate;
      const reply = state.putReplies.shift() ?? "echo";
      if (reply === "echo") {
        const sessionPart = body.leboncoinSession;
        if (sessionPart?.remove) {
          state.session = { ...noSession, revision: state.session.revision + 1, updatedAt: timestamp };
        } else if (sessionPart?.value?.trim()) {
          state.session = { ...noSession, saved: true, hint: hintOf(extracted(sessionPart.value)), revision: state.session.revision + 1, updatedAt: timestamp, status: "active" };
        }
        const tokenPart = body.claudeToken;
        if (tokenPart?.remove) state.token = { ...noClaudeToken, updatedAt: timestamp };
        else if (tokenPart?.value?.trim()) state.token = { ...noClaudeToken, saved: true, hint: hintOf(tokenPart.value.trim()), updatedAt: timestamp };
        await fulfill({ json: { session: state.session, claudeToken: state.token } });
      } else {
        await fulfill(reply);
      }
    } else {
      state.unexpected.push(`${method} ${path}`);
      await route.abort();
    }
  });
  return state;
}

function menuTrigger(page: Page) {
  return page.getByRole("button", { name: "Application menu", exact: true });
}

async function openSettings(page: Page) {
  await menuTrigger(page).click();
  await page.getByRole("menuitem", { name: "Settings", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Settings" });
  await expect(dialog).toBeVisible();
  return dialog;
}

function sessionField(page: Page) {
  return page.getByRole("dialog", { name: "Settings" }).getByRole("textbox", { name: "LeBonCoin session" });
}

function saveButton(page: Page) {
  return page.getByRole("dialog", { name: "Settings" }).getByRole("button", { name: /^Sav(e|ing…)$/ });
}

function tokenField(page: Page) {
  return page.getByRole("dialog", { name: "Settings" }).getByRole("textbox", { name: "Claude token" });
}

function dialogButton(page: Page, name: string) {
  return page.getByRole("dialog", { name: "Settings" }).getByRole("button", { name, exact: true });
}

const sessionHint = (hint: string) => `A session is saved: ••••${hint}.`;
const tokenHint = (hint: string) => `A token is saved: ••••${hint}.`;
const sessionPending = "The saved session will be removed when you save.";
const tokenPending = "The saved token will be removed when you save.";
const stateLine = /^(A (session|token) is saved|No (session|token) is saved|The saved (session|token) will be removed)/;

async function openLoaded(page: Page) {
  const dialog = await openSettings(page);
  await expect(sessionField(page)).toBeEnabled();
  return dialog;
}

// No remove or undo action can be used (loading, load failure or nothing saved).
async function expectNoUsableRemoveAction(page: Page) {
  const actions = page.getByRole("dialog", { name: "Settings" }).getByRole("button", { name: /^(Remove|Undo) (session|token)( removal)?$/ });
  for (const action of await actions.all()) await expect(action).toBeDisabled();
}

// The request bodies never carry a hint or the masked hint text.
function expectNoHintSent(puts: SaveBody[], ...hints: string[]) {
  const sent = JSON.stringify(puts);
  expect(sent).not.toContain("••••");
  for (const hint of hints) expect(sent).not.toContain(hint);
}

test("header menu: visible on every page, Information and Settings entries, keyboard and dismissal", async ({ page, context }) => {
  const api = await mockApi(context);
  let release!: () => void;
  api.listGate = new Promise<void>((resolve) => { release = resolve; });
  await page.goto("/");
  await expect(page.getByText("Loading tracked items…", { exact: true })).toBeVisible();
  await expect(menuTrigger(page)).toBeVisible();
  api.listError = true;
  release();
  await expect(page.getByText("Could not load tracked items", { exact: true })).toBeVisible();
  await expect(menuTrigger(page)).toBeVisible();
  await expect(page.getByRole("banner")).not.toContainText(/sign|user|profile|account/i);

  const trigger = menuTrigger(page);
  await expect(trigger).toHaveAttribute("aria-expanded", "false");
  await trigger.click();
  await expect(trigger).toHaveAttribute("aria-expanded", "true");
  await expect(page.getByRole("menuitem")).toHaveText(["Information", "Settings"]);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("menuitem")).toHaveCount(0);
  await expect(trigger).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("menuitem", { name: "Settings" })).toBeVisible();
  await page.keyboard.press("Escape");
  await page.keyboard.press("Space");
  await expect(page.getByRole("menuitem", { name: "Settings" })).toBeVisible();
  await page.mouse.click(10, 300);
  await expect(page.getByRole("menuitem")).toHaveCount(0);
  await trigger.click();
  await trigger.click();
  await expect(page.getByRole("menuitem")).toHaveCount(0);
  expect(api.gets).toBe(0);

  api.listError = false;
  await page.goto(`/items/${item.id}`);
  await expect(page.getByRole("heading", { name: "LeBoncoin bicycle" })).toBeVisible();
  await expect(menuTrigger(page)).toBeVisible();
  await menuTrigger(page).focus();
  await page.keyboard.press("Enter");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("dialog", { name: "Settings" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "LeBoncoin bicycle" })).toBeAttached();
  await expect(page).toHaveURL(`/items/${item.id}`);
});

test("TC-012 (#265), TC-027 (#305) settings shows the hints as text, empty inputs and help texts saying an empty input keeps the secret", async ({ page, context }) => {
  const api = await mockApi(context);
  let release!: () => void;
  api.getGate = new Promise<void>((resolve) => { release = resolve; });
  await page.goto("/");
  const dialog = await openSettings(page);
  await expect(dialog.getByText("Loading settings…")).toBeVisible();
  await expect(saveButton(page)).toBeDisabled();
  await expect(sessionField(page)).toBeDisabled();
  await expect(tokenField(page)).toBeDisabled();
  await expect(dialog.getByText(stateLine)).toHaveCount(0);
  await expectNoUsableRemoveAction(page);
  release();
  await expect(sessionField(page)).toBeEnabled();
  await expect(sessionField(page)).toHaveValue("");
  await expect(tokenField(page)).toHaveValue("");
  await expect(dialog.getByText(sessionHint("9f3a"), { exact: true })).toBeVisible();
  await expect(dialog.getByText(tokenHint("wxyz"), { exact: true })).toBeVisible();
  await expect(dialog).toContainText("Paste the datadome value or a cookie string containing datadome=…. Leave it empty to keep the saved session.");
  await expect(dialog).toContainText("Paste the token printed by claude setup-token (Claude Pro/Max subscription). It is used for Amazon and LeBoncoin AI reviews. Leave it empty to keep the saved token.");
  await expect(dialog).not.toContainText("It is used for LeBoncoin AI reviews.");
  await expect(dialog).not.toContainText("AI reviews are unavailable");
  await expect(dialog).not.toContainText(/empty field|save an empty/i);
  await expect(dialogButton(page, "Remove session")).toBeEnabled();
  await expect(dialogButton(page, "Remove token")).toBeEnabled();
  await expect(saveButton(page)).toBeEnabled();
  await expect(dialog.getByText(/rejected|failed|expired|revoked/)).toHaveCount(0);
  expect(api.puts).toEqual([]);
});

test("TC-012 (#265) nothing saved: each entry says none is saved and offers no remove action", async ({ page, context }) => {
  const api = await mockApi(context, noSession, noClaudeToken);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await expect(dialog.getByText("No session is saved.", { exact: true })).toBeVisible();
  await expect(dialog.getByText("No token is saved.", { exact: true })).toBeVisible();
  await expect(dialog).toContainText("AI reviews are unavailable until a token is saved.");
  await expect(dialog.getByRole("button", { name: /^Remove (session|token)$/ })).toHaveCount(0);
  await expect(sessionField(page)).toHaveValue("");
  await expect(tokenField(page)).toHaveValue("");
  expect(api.puts).toEqual([]);
});

test("TC-012 (#265) a short secret is shown as saved without any character", async ({ page, context }) => {
  await mockApi(context, { ...activeSession, hint: null }, { ...savedToken, hint: null });
  await page.goto("/");
  const dialog = await openLoaded(page);
  await expect(dialog.getByText("A session is saved.", { exact: true })).toBeVisible();
  await expect(dialog.getByText("A token is saved.", { exact: true })).toBeVisible();
  await expect(dialog).not.toContainText("••••");
  await expect(dialogButton(page, "Remove session")).toBeEnabled();
  await expect(dialogButton(page, "Remove token")).toBeEnabled();
});

test("TC-012 (#265) load failure disables saving; cancel closes and reopening retries", async ({ page, context }) => {
  const api = await mockApi(context);
  api.getError = true;
  await page.goto("/");
  const dialog = await openSettings(page);
  await expect(dialog.getByText("Could not load settings")).toBeVisible();
  await expect(dialog).toContainText("The server could not complete the request.");
  await expect(dialog.getByRole("textbox")).toHaveCount(0);
  await expect(dialog.getByText(stateLine)).toHaveCount(0);
  await expectNoUsableRemoveAction(page);
  await expect(saveButton(page)).toBeDisabled();
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expect(dialog).toBeHidden();
  await expect(menuTrigger(page)).toBeFocused();
  api.getError = false;
  await openLoaded(page);
  await expect(sessionField(page)).toHaveValue("");
  await expect(dialog.getByText(sessionHint("9f3a"), { exact: true })).toBeVisible();
  expect(api.gets).toBe(2);
  expect(api.puts).toEqual([]);
});

test("TC-013 (#265) saving a session sends only the typed session and its revision; reopening shows the new hint", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await sessionField(page).fill(`datadome=${sessionN}`);
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([{ leboncoinSession: { value: `datadome=${sessionN}`, revision: 7 } }]);
  expectNoHintSent(api.puts, "wxyz", "9f3a");
  await expect(menuTrigger(page)).toBeFocused();
  await openLoaded(page);
  await expect(sessionField(page)).toHaveValue("");
  await expect(tokenField(page)).toHaveValue("");
  await expect(dialog.getByText(sessionHint("n0p1"), { exact: true })).toBeVisible();
  await expect(dialog.getByText(tokenHint("wxyz"), { exact: true })).toBeVisible();
  expect(api.gets).toBe(2);
});

test("TC-013 (#265) a cookie string is sent as typed", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await sessionField(page).fill(`Cookie: a=1; datadome=${sessionN}; b=2`);
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([{ leboncoinSession: { value: `Cookie: a=1; datadome=${sessionN}; b=2`, revision: 7 } }]);
});

test("TC-013 (#265) both inputs empty or blank and no removal: no request, the modal closes and nothing changes", async ({ page, context }) => {
  const api = await mockApi(context, { ...activeSession, lastAttempt: { outcome: "rejected", attemptedAt: "2026-10-03T20:00:00Z" } },
    { ...savedToken, lastRejectedAt: "2026-10-03T20:00:00Z" });
  await page.goto("/");
  let dialog = await openLoaded(page);
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  dialog = await openLoaded(page);
  await sessionField(page).fill("   \n  ");
  await tokenField(page).fill("   ");
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([]);
  dialog = await openLoaded(page);
  await expect(dialog.getByText(sessionHint("9f3a"), { exact: true })).toBeVisible();
  await expect(dialog.getByText(tokenHint("wxyz"), { exact: true })).toBeVisible();
  await expect(dialog.getByText(/LeBoncoin rejected this session on 03 Oct 2026, 20:00 UTC/)).toBeVisible();
  await expect(dialog.getByText(/Claude rejected this token for an AI review on 03 Oct 2026, 20:00 UTC/)).toBeVisible();
});

test("TC-013 (#265) invalid session shows the server message on the field and keeps input", async ({ page, context }) => {
  const api = await mockApi(context);
  api.putReplies.push(invalidSession);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await sessionField(page).fill("a=1; b=2");
  await saveButton(page).click();
  await expect(sessionField(page)).toHaveAttribute("aria-invalid", "true");
  await expect(dialog.getByText("No datadome cookie was found in the pasted text.")).toBeVisible();
  await expect(sessionField(page)).toHaveValue("a=1; b=2");
  await expect(tokenField(page)).not.toHaveAttribute("aria-invalid", "true");
  await sessionField(page).fill(`a=1; b=2; datadome=${sessionN}`);
  await expect(sessionField(page)).not.toHaveAttribute("aria-invalid", "true");
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([
    { leboncoinSession: { value: "a=1; b=2", revision: 7 } },
    { leboncoinSession: { value: `a=1; b=2; datadome=${sessionN}`, revision: 7 } },
  ]);
});

test("TC-013 (#265) server failure keeps input and a retry sends the same request", async ({ page, context }) => {
  const api = await mockApi(context);
  api.putReplies.push(serverFailure);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await sessionField(page).fill(`datadome=${sessionN}`);
  await saveButton(page).click();
  await expect(dialog.getByText("Could not save settings")).toBeVisible();
  await expect(sessionField(page)).toHaveValue(`datadome=${sessionN}`);
  await expect(saveButton(page)).toBeEnabled();
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  const request = { leboncoinSession: { value: `datadome=${sessionN}`, revision: 7 } };
  expect(api.puts).toEqual([request, request]);
});

test("TC-015 (#265) changed session warns when replacing, keeps input, blocks save until reopened", async ({ page, context }) => {
  const api = await mockApi(context);
  api.putReplies.push(sessionChanged);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await sessionField(page).fill(`datadome=${sessionN}`);
  await saveButton(page).click();
  await expect(dialog.getByText("Session changed", { exact: true })).toBeVisible();
  await expect(dialog).toContainText("close and reopen Settings before saving");
  await expect(sessionField(page)).toHaveValue(`datadome=${sessionN}`);
  await expect(sessionField(page)).toBeEditable();
  await expect(saveButton(page)).toBeDisabled();
  api.session = { ...activeSession, hint: "y7k2", revision: 8, lastAttempt: { outcome: "accepted", attemptedAt: timestamp } };
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await openLoaded(page);
  await expect(dialog.getByText(sessionHint("y7k2"), { exact: true })).toBeVisible();
  await expect(dialog.getByText("Session changed", { exact: true })).toHaveCount(0);
  await expect(sessionField(page)).toHaveValue("");
  await sessionField(page).fill(`datadome=${sessionN}`);
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([
    { leboncoinSession: { value: `datadome=${sessionN}`, revision: 7 } },
    { leboncoinSession: { value: `datadome=${sessionN}`, revision: 8 } },
  ]);
});

test("TC-015 (#265) changed session warns when removing and keeps the pending removal", async ({ page, context }) => {
  const api = await mockApi(context);
  api.putReplies.push(sessionChanged);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await dialogButton(page, "Remove session").click();
  await saveButton(page).click();
  await expect(dialog.getByText("Session changed", { exact: true })).toBeVisible();
  await expect(dialog.getByText(sessionPending, { exact: true })).toBeVisible();
  await expect(dialogButton(page, "Undo session removal")).toBeVisible();
  await expect(saveButton(page)).toBeDisabled();
  api.session = { ...activeSession, hint: "y7k2", revision: 8 };
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await openLoaded(page);
  await expect(dialog.getByText(sessionHint("y7k2"), { exact: true })).toBeVisible();
  await expect(dialog.getByText(sessionPending, { exact: true })).toHaveCount(0);
  await dialogButton(page, "Remove session").click();
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([{ leboncoinSession: { remove: true, revision: 7 } }, { leboncoinSession: { remove: true, revision: 8 } }]);
});

test("TC-015 (#265) a token-only save asks for no session check and shows no warning", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await tokenField(page).fill(tokenU);
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([{ claudeToken: { value: tokenU } }]);
  await expect(page.getByText("Session changed", { exact: true })).toHaveCount(0);
});

test("TC-014 (#265) Remove session marks the session for removal; Save sends only the removal", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await dialogButton(page, "Remove session").click();
  await expect(dialog.getByText(sessionPending, { exact: true })).toBeVisible();
  await expect(dialog.getByText(sessionHint("9f3a"), { exact: true })).toHaveCount(0);
  await expect(sessionField(page)).toBeDisabled();
  await expect(dialogButton(page, "Undo session removal")).toBeEnabled();
  await expect(dialog.getByText(tokenHint("wxyz"), { exact: true })).toBeVisible();
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([{ leboncoinSession: { remove: true, revision: 7 } }]);
  await openLoaded(page);
  await expect(dialog.getByText("No session is saved.", { exact: true })).toBeVisible();
  await expect(dialog.getByRole("button", { name: /session/ })).toHaveCount(0);
  await expect(dialog.getByText(tokenHint("wxyz"), { exact: true })).toBeVisible();
});

test("TC-014 (#265) undoing a session removal makes the input usable and Save then sends no removal", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await dialogButton(page, "Remove session").click();
  await dialogButton(page, "Undo session removal").click();
  await expect(dialog.getByText(sessionPending, { exact: true })).toHaveCount(0);
  await expect(dialog.getByText(sessionHint("9f3a"), { exact: true })).toBeVisible();
  await expect(sessionField(page)).toBeEnabled();
  await expect(sessionField(page)).toHaveValue("");
  await expect(dialogButton(page, "Remove session")).toBeEnabled();
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts.filter((body) => body.leboncoinSession)).toEqual([]);
});

test("TC-014 (#265) Cancel or Escape discards a pending removal without a request", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  let dialog = await openLoaded(page);
  await dialogButton(page, "Remove session").click();
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expect(dialog).toBeHidden();
  dialog = await openLoaded(page);
  await expect(dialog.getByText(sessionHint("9f3a"), { exact: true })).toBeVisible();
  await expect(dialog.getByText(sessionPending, { exact: true })).toHaveCount(0);
  await dialogButton(page, "Remove session").click();
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  dialog = await openLoaded(page);
  await expect(dialog.getByText(sessionPending, { exact: true })).toHaveCount(0);
  await expect(dialogButton(page, "Remove session")).toBeEnabled();
  await expect(sessionField(page)).toBeEnabled();
  expect(api.puts).toEqual([]);
});

test("TC-014 (#265) removing the token and pasting a new session send one request with both", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await dialogButton(page, "Remove token").click();
  await sessionField(page).fill(`datadome=${sessionN}`);
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([{ leboncoinSession: { value: `datadome=${sessionN}`, revision: 7 }, claudeToken: { remove: true } }]);
});

test("TC-014 (#265) text typed before choosing Remove session is not sent", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await sessionField(page).fill(`datadome=${sessionN}`);
  await dialogButton(page, "Remove session").click();
  await expect(sessionField(page)).toHaveValue("");
  await expect(sessionField(page)).toBeDisabled();
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([{ leboncoinSession: { remove: true, revision: 7 } }]);
  expect(JSON.stringify(api.puts)).not.toContain(sessionN);
});

test("TC-014 (#265) a refused save keeps the pending removals for a retry", async ({ page, context }) => {
  const api = await mockApi(context);
  api.putReplies.push(invalidSession, serverFailure);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await dialogButton(page, "Remove token").click();
  await sessionField(page).fill("a=1; b=2");
  await saveButton(page).click();
  await expect(dialog.getByText("No datadome cookie was found in the pasted text.")).toBeVisible();
  await expect(dialog.getByText(tokenPending, { exact: true })).toBeVisible();
  await expect(dialogButton(page, "Undo token removal")).toBeEnabled();
  await expect(tokenField(page)).toBeDisabled();
  await dialogButton(page, "Remove session").click();
  await saveButton(page).click();
  await expect(dialog.getByText("Could not save settings")).toBeVisible();
  await expect(dialog.getByText(tokenPending, { exact: true })).toBeVisible();
  await expect(dialog.getByText(sessionPending, { exact: true })).toBeVisible();
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  const both = { leboncoinSession: { remove: true, revision: 7 }, claudeToken: { remove: true } };
  expect(api.puts).toEqual([{ leboncoinSession: { value: "a=1; b=2", revision: 7 }, claudeToken: { remove: true } }, both, both]);
});

test("TC-012 (#265) cancel and Escape discard typed text; reopening shows empty inputs", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  let dialog = await openLoaded(page);
  await sessionField(page).fill(`datadome=${sessionN}`);
  await tokenField(page).fill(tokenU);
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expect(dialog).toBeHidden();
  dialog = await openLoaded(page);
  await expect(sessionField(page)).toHaveValue("");
  await expect(tokenField(page)).toHaveValue("");
  await expect(dialog.getByText(sessionHint("9f3a"), { exact: true })).toBeVisible();
  await sessionField(page).fill(`datadome=${sessionN}`);
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await expect(menuTrigger(page)).toBeFocused();
  await openLoaded(page);
  await expect(sessionField(page)).toHaveValue("");
  expect(api.puts).toEqual([]);
});

test("TC-013 (#265) saving in progress blocks closing, removal and duplicate saves", async ({ page, context }) => {
  const api = await mockApi(context);
  let release!: () => void;
  api.putGate = new Promise<void>((resolve) => { release = resolve; });
  await page.goto("/");
  const dialog = await openLoaded(page);
  await sessionField(page).fill(`datadome=${sessionN}`);
  await saveButton(page).click();
  await expect(saveButton(page)).toHaveText("Saving…");
  await expect(saveButton(page)).toBeDisabled();
  await expect(sessionField(page)).toBeDisabled();
  await expect(dialogButton(page, "Remove session")).toBeDisabled();
  await expect(dialogButton(page, "Remove token")).toBeDisabled();
  await saveButton(page).click({ force: true });
  await page.keyboard.press("Escape");
  await dialog.getByRole("button", { name: "Cancel" }).click({ force: true });
  await expect(dialog).toBeVisible();
  release();
  await expect(dialog).toBeHidden();
  expect(api.puts).toHaveLength(1);
});

// Issue #286: a whitespace-only input of any length leaves the saved secret untouched.
const blankW9000 = " ".repeat(9000);
const blankC1025 = " ".repeat(1025);
const tooLongSession = { status: 400, json: { error: { code: "INVALID_SESSION", message: "The pasted text is too long (maximum 8192 characters)." } } };
const warnedSession = { ...activeSession, lastAttempt: { outcome: "rejected", attemptedAt: "2026-10-03T20:00:00Z" } };
const warnedToken = { ...savedToken, lastRejectedAt: "2026-10-03T20:00:00Z" };

// No request replaces or removes a secret, or carries a long blank input.
function expectNoSecretChangeSent(puts: SaveBody[]) {
  for (const put of puts) {
    expect(put.leboncoinSession?.remove).toBeFalsy();
    expect(put.leboncoinSession?.value?.trim() ?? "").toBe("");
    expect(put.claudeToken?.remove).toBeFalsy();
    expect(put.claudeToken?.value?.trim() ?? "").toBe("");
  }
  expect(JSON.stringify(puts)).not.toContain(" ".repeat(1025));
}

async function expectUntouchedAfterReopening(page: Page) {
  const dialog = await openLoaded(page);
  await expect(sessionField(page)).toHaveValue("");
  await expect(tokenField(page)).toHaveValue("");
  await expect(dialog.getByText(sessionHint("9f3a"), { exact: true })).toBeVisible();
  await expect(dialog.getByText(tokenHint("wxyz"), { exact: true })).toBeVisible();
  await expect(dialog.getByText(/LeBoncoin rejected this session on 03 Oct 2026, 20:00 UTC/)).toBeVisible();
  await expect(dialog.getByText(/Claude rejected this token for an AI review on 03 Oct 2026, 20:00 UTC/)).toBeVisible();
}

for (const { name, session, token } of [
  { name: "a 9000-space session paste", session: blankW9000, token: "" },
  { name: "both inputs filled with long whitespace", session: blankW9000, token: blankC1025 },
]) {
  test(`long whitespace TC-005 ${name} saves without a "too long" message and changes nothing`, async ({ page, context }) => {
    const api = await mockApi(context, warnedSession, warnedToken);
    await page.goto("/");
    const dialog = await openLoaded(page);
    await sessionField(page).fill(session);
    await tokenField(page).fill(token);
    await saveButton(page).click();
    await expect(dialog).toBeHidden();
    await expect(page.getByText(/too long/i)).toHaveCount(0);
    expectNoSecretChangeSent(api.puts);
    await expectUntouchedAfterReopening(page);
  });
}

test("long whitespace TC-005 a long paste that is not whitespace only shows the server's too long message", async ({ page, context }) => {
  const api = await mockApi(context);
  api.putReplies.push(tooLongSession);
  const value = `${blankW9000}abc`;
  await page.goto("/");
  const dialog = await openLoaded(page);
  await sessionField(page).fill(value);
  await saveButton(page).click();
  await expect(sessionField(page)).toHaveAttribute("aria-invalid", "true");
  await expect(dialog.getByText("The pasted text is too long (maximum 8192 characters).")).toBeVisible();
  await expect(dialog).toBeVisible();
  await expect(sessionField(page)).toHaveValue(value);
  await expect(tokenField(page)).not.toHaveAttribute("aria-invalid", "true");
  expect(api.puts).toEqual([{ leboncoinSession: { value, revision: 7 } }]);
});

test("long whitespace TC-005 Cancel after a 9000-space paste sends nothing; reopening shows an empty input", async ({ page, context }) => {
  const api = await mockApi(context, warnedSession, warnedToken);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await sessionField(page).fill(blankW9000);
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expect(dialog).toBeHidden();
  await expectUntouchedAfterReopening(page);
  expect(api.puts).toEqual([]);
});

const notUsed = "It is no longer used. Capture a new session and save it here, or remove it.";
const hintCases: { name: string; session: Session; state: string; text: string | RegExp | null }[] = [
  { name: "rejected", session: { ...activeSession, lastAttempt: { outcome: "rejected", attemptedAt: "2026-10-03T20:00:00Z" } }, state: sessionHint("9f3a"),
    text: /LeBoncoin rejected this session on 03 Oct 2026, 20:00 UTC\. Capture a new session and save it here\./ },
  { name: "failed", session: { ...activeSession, lastAttempt: { outcome: "failed", attemptedAt: "2026-10-03T20:00:00Z" } }, state: sessionHint("9f3a"),
    text: /The last LeBoncoin check using this session failed on 03 Oct 2026, 20:00 UTC for a reason other than a rejection\./ },
  { name: "expired", session: { ...activeSession, status: "expired", expiresAt: "2026-10-02T10:00:00Z",
    lastAttempt: { outcome: "rejected", attemptedAt: "2026-10-03T20:00:00Z" } }, state: sessionHint("9f3a"),
    text: `This session expired on 02 Oct 2026, 10:00 UTC. ${notUsed}` },
  { name: "revoked", session: { ...activeSession, status: "revoked", revokedAt: "2026-10-03T21:00:00Z" }, state: sessionHint("9f3a"),
    text: `LeBoncoin revoked this session on 03 Oct 2026, 21:00 UTC. ${notUsed}` },
  { name: "revoked without a remaining value", session: { ...noSession, revision: 8, status: "revoked", revokedAt: "2026-10-03T21:00:00Z" },
    state: "No session is saved.", text: `LeBoncoin revoked this session on 03 Oct 2026, 21:00 UTC. ${notUsed}` },
  { name: "renewed", session: { ...activeSession, hint: "y7k2", revision: 8, lastAttempt: { outcome: "accepted", attemptedAt: timestamp } },
    state: sessionHint("y7k2"), text: null },
  { name: "accepted", session: { ...activeSession, lastAttempt: { outcome: "accepted", attemptedAt: timestamp } }, state: sessionHint("9f3a"), text: null },
  { name: "unused", session: activeSession, state: sessionHint("9f3a"), text: null },
  { name: "none", session: noSession, state: "No session is saved.", text: null },
];

for (const { name, session, state, text } of hintCases) {
  test(`TC-016 (#265) hint and warning for ${name} session`, async ({ page, context }) => {
    await mockApi(context, session);
    await page.goto("/");
    const dialog = await openLoaded(page);
    await expect(sessionField(page)).toHaveValue("");
    await expect(dialog.getByText(state, { exact: true })).toBeVisible();
    await expect(dialog).not.toContainText(/empty field/i);
    if (text) {
      await expect(dialog.getByText(text)).toBeVisible();
      await expect(dialog.getByText(/rejected|failed|expired|revoked/)).toHaveCount(1);
    } else {
      await expect(dialog.getByText(/rejected|failed|expired|revoked/)).toHaveCount(0);
    }
  });
}

test("TC-016 (#265) after a successful replacement the reopened modal shows no warning", async ({ page, context }) => {
  await mockApi(context, { ...activeSession, lastAttempt: { outcome: "rejected", attemptedAt: "2026-10-03T20:00:00Z" } });
  await page.goto("/");
  const dialog = await openLoaded(page);
  await expect(dialog.getByText(/LeBoncoin rejected this session/)).toBeVisible();
  await sessionField(page).fill(`datadome=${sessionN}`);
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  await openLoaded(page);
  await expect(dialog.getByText(sessionHint("n0p1"), { exact: true })).toBeVisible();
  await expect(dialog.getByText(/rejected|failed|expired|revoked/)).toHaveCount(0);
});

test("menu cannot be used while another modal is open", async ({ page, context }) => {
  await mockApi(context);
  await page.goto("/");
  const box = await menuTrigger(page).boundingBox();
  await page.getByRole("button", { name: "Add item", exact: true }).first().click();
  await expect(page.getByRole("dialog", { name: "Add tracked item" })).toBeVisible();
  await page.mouse.click(box!.x + box!.width / 2, box!.y + box!.height / 2);
  await expect(page.getByRole("menuitem", { name: "Settings" })).toHaveCount(0);
  await expect(page.getByRole("dialog", { name: "Settings" })).toHaveCount(0);
});

test("narrow viewport keeps the menu and modal usable without horizontal scroll", async ({ page, context }) => {
  await mockApi(context, { ...activeSession, lastAttempt: { outcome: "rejected", attemptedAt: "2026-10-03T20:00:00Z" } });
  await page.setViewportSize({ width: 400, height: 800 });
  await page.goto("/");
  const trigger = menuTrigger(page);
  await expect(trigger).toBeVisible();
  const triggerBox = (await trigger.boundingBox())!;
  for (const other of [page.getByRole("link", { name: /Price follower/ }), page.getByRole("button", { name: "Add item", exact: true }).first()]) {
    const box = (await other.boundingBox())!;
    expect(box.x + box.width <= triggerBox.x || triggerBox.x + triggerBox.width <= box.x).toBe(true);
  }
  expect(triggerBox.x + triggerBox.width).toBeLessThanOrEqual(400);
  await trigger.click();
  const menuBox = (await page.getByRole("menu").boundingBox())!;
  expect(menuBox.x).toBeGreaterThanOrEqual(0);
  expect(menuBox.x + menuBox.width).toBeLessThanOrEqual(400);
  await page.getByRole("menuitem", { name: "Settings" }).click();
  await expect(sessionField(page)).toBeEnabled();
  await expect(sessionField(page)).toHaveValue("");
  await expect(saveButton(page)).toBeInViewport();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
});

// Everything the page keeps after the modal closed: storage, IndexedDB, cookies, DOM, form values and URL.
async function browserState(page: Page) {
  const pageState = await page.evaluate(async () => {
    const databases = indexedDB.databases ? await indexedDB.databases() : [];
    const values = [...document.querySelectorAll("input, textarea")].map((field) => (field as HTMLInputElement).value);
    return JSON.stringify({ local: { ...localStorage }, session: { ...sessionStorage }, databases, values })
      + document.documentElement.outerHTML + location.href;
  });
  return pageState + JSON.stringify(await page.context().cookies());
}

async function expectNoTypedSecret(page: Page) {
  await expect(page.getByRole("dialog", { name: "Settings" })).toBeHidden();
  const state = await browserState(page);
  for (const secret of [tokenU, sessionN]) expect(state).not.toContain(secret);
}

async function typeBothSecrets(page: Page) {
  await expect(sessionField(page)).toHaveValue("");
  await expect(tokenField(page)).toHaveValue("");
  await sessionField(page).fill(`datadome=${sessionN}`);
  await tokenField(page).fill(tokenU);
}

async function secretLifecycle(page: Page, api: Awaited<ReturnType<typeof mockApi>>) {
  let dialog = await openLoaded(page);
  await typeBothSecrets(page);
  await saveButton(page).click();
  await expectNoTypedSecret(page);
  dialog = await openLoaded(page);
  await typeBothSecrets(page);
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expectNoTypedSecret(page);
  api.putReplies.push(serverFailure);
  dialog = await openLoaded(page);
  await typeBothSecrets(page);
  await saveButton(page).click();
  await expect(dialog.getByText("Could not save settings")).toBeVisible();
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expectNoTypedSecret(page);
  await openLoaded(page);
  await expect(sessionField(page)).toHaveValue("");
  await expect(tokenField(page)).toHaveValue("");
  await page.keyboard.press("Escape");
  await expectNoTypedSecret(page);
}

test("TC-017 (#265) the browser holds no full secret after the modal closes", async ({ page, context }) => {
  const api = await mockApi(context);
  const apiRequests: string[] = [];
  page.on("request", (request) => {
    const url = new URL(request.url());
    if (url.pathname.startsWith("/api/")) apiRequests.push(`${request.method()} ${url.pathname}`);
  });
  await page.goto("/");
  await secretLifecycle(page, api);
  expect(api.puts).toHaveLength(2);
  for (const response of api.responses) {
    for (const secret of [tokenT, tokenU, sessionN]) expect(response).not.toContain(secret);
  }
  expect(apiRequests.filter((request) => request.startsWith("PUT ") && request !== "PUT /api/v1/settings")).toEqual([]);
});

test("TC-017 (#265) narrow viewport and page reload give the same result", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.setViewportSize({ width: 400, height: 800 });
  await page.goto("/");
  await secretLifecycle(page, api);
  await page.reload();
  await expect(menuTrigger(page)).toBeVisible();
  await expectNoTypedSecret(page);
  await secretLifecycle(page, api);
  expect(api.puts).toHaveLength(4);
});

// Tabs forward until the focused element has the given accessible text.
async function tabTo(page: Page, name: string) {
  for (let i = 0; i < 25; i += 1) {
    await page.keyboard.press("Tab");
    const focused = await page.evaluate(() => (document.activeElement?.closest("[role=dialog]") ? document.activeElement.textContent?.trim() : null));
    if (focused === name) return;
  }
  throw new Error(`Tab did not reach "${name}" in the Settings dialog`);
}

test("TC-018 (#265) hints are the inputs' descriptions; remove and undo work from the keyboard", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await expect(sessionField(page)).toHaveAccessibleDescription(/A session is saved: ••••9f3a\./);
  await expect(tokenField(page)).toHaveAccessibleDescription(/A token is saved: ••••wxyz\./);

  await tabTo(page, "Remove session");
  await expect(dialogButton(page, "Remove session")).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(dialogButton(page, "Undo session removal")).toBeFocused();
  await expect(sessionField(page)).toHaveAccessibleDescription(new RegExp(sessionPending.replace(/\./g, "\\.")));
  await expect(dialog.locator("[aria-live=polite]").filter({ hasText: sessionPending })).toHaveCount(1);
  await page.keyboard.press("Space");
  await expect(dialogButton(page, "Remove session")).toBeFocused();
  await expect(sessionField(page)).toHaveAccessibleDescription(/A session is saved: ••••9f3a\./);
  await expect(dialog.locator("[aria-live=polite]").filter({ hasText: sessionHint("9f3a") })).toHaveCount(1);

  await tabTo(page, "Remove token");
  await page.keyboard.press("Space");
  await expect(dialogButton(page, "Undo token removal")).toBeFocused();
  await expect(tokenField(page)).toHaveAccessibleDescription(new RegExp(tokenPending.replace(/\./g, "\\.")));
  await expect(dialog.locator("[aria-live=polite]").filter({ hasText: tokenPending })).toHaveCount(1);
  await page.keyboard.press("Enter");
  await expect(dialogButton(page, "Remove token")).toBeFocused();
  await expect(tokenField(page)).toBeEnabled();

  await expectTabbingStaysInDialog(page);
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([]);
});

test("TC-018 (#265) at 400 px the hints, actions and inputs fit without horizontal scrolling", async ({ page, context }) => {
  await mockApi(context, { ...activeSession, status: "expired", expiresAt: "2026-10-02T10:00:00Z" }, { ...savedToken, lastRejectedAt: "2026-10-03T20:00:00Z" });
  await page.setViewportSize({ width: 400, height: 800 });
  await page.goto("/");
  const dialog = await openLoaded(page);
  await dialogButton(page, "Remove session").click();
  for (const target of [
    dialog.getByText(sessionPending, { exact: true }), dialog.getByText(tokenHint("wxyz"), { exact: true }),
    dialogButton(page, "Undo session removal"), dialogButton(page, "Remove token"), sessionField(page), tokenField(page),
  ]) {
    await target.scrollIntoViewIfNeeded();
    await expect(target).toBeVisible();
    const box = (await target.boundingBox())!;
    expect(box.x).toBeGreaterThanOrEqual(0);
    expect(box.x + box.width).toBeLessThanOrEqual(400);
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
});

// Focus may move asynchronously (Carbon initial focus), so each assertion waits for it to settle.
async function expectFocusInDialog(page: Page) {
  await expect.poll(() => page.evaluate(() => Boolean(document.activeElement?.closest("[role=dialog]")))).toBe(true);
}

async function expectTabbingStaysInDialog(page: Page) {
  for (const key of ["Tab", "Tab", "Tab", "Tab", "Tab", "Shift+Tab", "Shift+Tab", "Shift+Tab", "Shift+Tab", "Shift+Tab", "Shift+Tab"]) {
    await page.keyboard.press(key);
    await expectFocusInDialog(page);
  }
}

test("QA-SET-F01: focus enters and stays in the dialog while loading, loaded and on error", async ({ page, context }) => {
  const api = await mockApi(context);
  let release!: () => void;
  api.getGate = new Promise<void>((resolve) => { release = resolve; });
  await page.goto("/");
  await openSettings(page);
  await expect(page.getByText("Loading settings…")).toBeVisible();
  await expectFocusInDialog(page);
  await expectTabbingStaysInDialog(page);
  release();
  await expect(sessionField(page)).toBeEnabled();
  await expectFocusInDialog(page);
  await expectTabbingStaysInDialog(page);
  await page.keyboard.press("Escape");
  await expect(menuTrigger(page)).toBeFocused();
  api.getError = true;
  await menuTrigger(page).press("Enter");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Enter");
  await expect(page.getByText("Could not load settings")).toBeVisible();
  await expectFocusInDialog(page);
  await expectTabbingStaysInDialog(page);
});

test("QA-SET-F02: header controls are unreachable behind Settings; no stacked modal", async ({ page, context }) => {
  await mockApi(context);
  await page.goto("/");
  await openSettings(page);
  await expect(sessionField(page)).toBeEnabled();
  for (let i = 0; i < 6; i += 1) {
    await page.keyboard.press("Tab");
    await expectFocusInDialog(page);
    expect(await page.evaluate(() => Boolean(document.activeElement?.closest("header")))).toBe(false);
    if (await page.evaluate(() => document.activeElement?.tagName !== "BUTTON")) continue;
    if (await page.evaluate(() => /Save|Cancel|Close/i.test(document.activeElement?.textContent + (document.activeElement?.getAttribute("aria-label") ?? "")))) continue;
    await page.keyboard.press("Enter");
  }
  await expect(page.locator("[role=dialog]:visible")).toHaveCount(1);
});

// Issue #215 (FR-APP-MENU-007): keys pressed without waiting act as the same keys pressed slowly.
async function throttleCpu(page: Page, context: BrowserContext) {
  const cdp = await context.newCDPSession(page);
  await cdp.send("Emulation.setCPUThrottlingRate", { rate: 6 });
}

// Loads the list page, then records every API request made afterwards.
async function listReady(page: Page) {
  await page.goto("/");
  await expect(page.getByText(/^1 item tracked/)).toBeVisible();
  await page.waitForLoadState("networkidle");
  const requests: string[] = [];
  page.on("request", (request) => {
    const url = new URL(request.url());
    if (url.pathname.startsWith("/api/")) requests.push(`${request.method()} ${url.pathname}`);
  });
  return requests;
}

async function expectMenuClosed(page: Page) {
  await expect(page.getByRole("menuitem")).toHaveCount(0);
  await expect(menuTrigger(page)).toBeFocused();
  await expect(menuTrigger(page)).toHaveAttribute("aria-expanded", "false");
}

async function expectMenuOpen(page: Page) {
  await expect(page.getByRole("menuitem")).toHaveText(["Information", "Settings"]);
  await expect(menuTrigger(page)).toHaveAttribute("aria-expanded", "true");
}

async function expectMenuState(page: Page, open: boolean) {
  if (open) await expectMenuOpen(page);
  else await expectMenuClosed(page);
}

test("TC-001 (#215) Escape at once after Enter or Space closes the menu", async ({ page, context }) => {
  const api = await mockApi(context);
  const requests = await listReady(page);
  await menuTrigger(page).focus();
  for (const open of ["Enter", "Space"]) {
    await page.keyboard.press(open);
    await page.keyboard.press("Escape");
    await expectMenuClosed(page);
  }
  await page.keyboard.press("Enter");
  await expectMenuOpen(page);
  await expect(page.getByRole("menuitem", { name: "Information", exact: true })).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await expect(page.getByRole("menuitem", { name: "Settings", exact: true })).toBeFocused();
  await page.keyboard.press("Escape");
  await expectMenuClosed(page);
  await expect(page).toHaveURL("/");
  await expect(page.locator("[role=dialog]:visible")).toHaveCount(0);
  expect(requests).toEqual([]);
  expect(api.gets).toBe(0);
});

test("TC-001 (#215) slow machine: Enter or Space then Escape closes the menu each time", async ({ page, context }) => {
  test.setTimeout(90_000);
  const api = await mockApi(context);
  const requests = await listReady(page);
  await throttleCpu(page, context);
  await menuTrigger(page).focus();
  for (let round = 0; round < 5; round += 1) {
    for (const open of ["Enter", "Space"]) {
      await page.keyboard.press(open);
      await page.keyboard.press("Escape");
      await expectMenuClosed(page);
    }
  }
  await page.keyboard.press("Enter");
  await expectMenuOpen(page);
  await page.keyboard.press("Escape");
  await expectMenuClosed(page);
  await expect(page).toHaveURL("/");
  expect(requests).toEqual([]);
  expect(api.gets).toBe(0);
});

// Each sequence alternates opening and closing keys; `open` is the state it leaves.
const quickSequences = [
  { keys: ["Enter", "Escape", "Enter"], open: true },
  { keys: ["Enter", "Escape", "Space"], open: true },
  { keys: ["Enter", "Escape", "Enter", "Escape"], open: false },
];

async function runQuickSequences(page: Page) {
  for (const { keys, open } of quickSequences) {
    for (const key of keys) await page.keyboard.press(key);
    await expectMenuState(page, open);
    if (open) {
      await page.keyboard.press("Escape");
      await expectMenuClosed(page);
    }
    for (const [index, key] of keys.entries()) {
      await page.keyboard.press(key);
      await expectMenuState(page, index % 2 === 0);
      if (index % 2 === 0) await expect(page.getByRole("menuitem", { name: "Information", exact: true })).toBeFocused();
    }
    await expectMenuState(page, open);
    if (open) {
      await page.keyboard.press("Escape");
      await expectMenuClosed(page);
    }
  }
}

test("TC-002 (#215) keys pressed in quick succession give the same result as slow keys", async ({ page, context }) => {
  const api = await mockApi(context);
  const requests = await listReady(page);
  await menuTrigger(page).focus();
  await runQuickSequences(page);
  await expect(page).toHaveURL("/");
  expect(requests).toEqual([]);
  expect(api.gets).toBe(0);
});

test("TC-002 (#215) slow machine: keys pressed in quick succession give the same result as slow keys", async ({ page, context }) => {
  test.setTimeout(90_000);
  await mockApi(context);
  await listReady(page);
  await throttleCpu(page, context);
  await menuTrigger(page).focus();
  await runQuickSequences(page);
});

test("TC-003 (#215) Escape after a pause, click then Escape, Escape while closed and the other ways to close are unchanged", async ({ page, context }) => {
  const api = await mockApi(context);
  const requests = await listReady(page);
  const trigger = menuTrigger(page);
  await trigger.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("menuitem", { name: "Information", exact: true })).toBeFocused();
  await page.keyboard.press("Escape");
  await expectMenuClosed(page);

  await trigger.click();
  await expectMenuOpen(page);
  await page.keyboard.press("Escape");
  await expectMenuClosed(page);

  await page.keyboard.press("Escape");
  await expectMenuClosed(page);
  await expect(page.locator("[role=dialog]:visible")).toHaveCount(0);
  await page.keyboard.press("Enter");
  await expectMenuOpen(page);
  await page.keyboard.press("Escape");
  await expectMenuClosed(page);

  await trigger.click();
  await expectMenuOpen(page);
  await trigger.click();
  await expect(page.getByRole("menuitem")).toHaveCount(0);
  await expect(trigger).toHaveAttribute("aria-expanded", "false");
  await expect(page).toHaveURL("/");
  expect(requests).toEqual([]);
  expect(api.gets).toBe(0);

  await page.goto(`/items/${item.id}`);
  const heading = page.getByRole("heading", { name: "LeBoncoin bicycle" });
  await expect(heading).toBeVisible();
  await menuTrigger(page).click();
  await expectMenuOpen(page);
  await heading.click();
  await expect(page.getByRole("menuitem")).toHaveCount(0);
  await expect(menuTrigger(page)).toHaveAttribute("aria-expanded", "false");
  await menuTrigger(page).focus();
  await page.keyboard.press("Enter");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("dialog", { name: "Settings" })).toBeVisible();
  await expect(heading).toBeAttached();
  await expect(page).toHaveURL(`/items/${item.id}`);
});

// Issue #225 (FR-APP-MENU-009): ArrowDown and ArrowUp pressed at once after opening the menu.
// The renderer handles each Playwright key in full, so Carbon has already focused the first entry
// when the next key arrives. The arrow key is therefore sent to the trigger as it loses focus to
// Carbon's move into the menu: the menu is open and placed, and focus is still on the trigger.
async function arrowKeyBeforeFocusMoves(page: Page, key: "ArrowDown" | "ArrowUp") {
  await menuTrigger(page).evaluate((trigger, key) => {
    trigger.addEventListener("blur", () => {
      trigger.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
    }, { once: true });
  }, key);
}

test("TC-001 (#225) slow machine: Enter, ArrowDown, Enter at once opens Settings in each of 5 rounds", async ({ page, context }) => {
  // TC-010 and TC-011 (#413): 5 synthetic rounds, then 5 real-key rounds.
  test.setTimeout(150_000);
  const api = await mockApi(context);
  const requests = await listReady(page);
  await throttleCpu(page, context);
  await menuTrigger(page).focus();
  const dialog = page.getByRole("dialog", { name: "Settings" });
  const assertRound = async (round: string) => {
    await expect(dialog, `Settings opened in ${round}`).toBeVisible();
    await expect(page.locator("[role=dialog]:visible"), `one dialog in ${round}`).toHaveCount(1);
    await expect(page.getByRole("menuitem"), `menu closed behind Settings in ${round}`).toHaveCount(0);
    await expect(sessionField(page), `session field enabled in ${round}`).toBeEnabled();
    await page.keyboard.press("Escape");
    await expect(dialog, `Settings closed in ${round}`).toBeHidden();
    await expectMenuClosed(page);
  };
  // Synthetic rounds: the regression check of focusEntryFromTrigger.
  for (let round = 1; round <= 5; round += 1) {
    await arrowKeyBeforeFocusMoves(page, "ArrowDown");
    await page.keyboard.press("Enter");
    await page.keyboard.press("Enter");
    await assertRound(`synthetic round ${round}`);
  }
  // Real-key rounds (#413): real keys pressed in quick succession, handled by Carbon.
  for (let round = 1; round <= 5; round += 1) {
    await page.keyboard.press("Enter");
    await page.keyboard.press("ArrowDown");
    await page.keyboard.press("Enter");
    await assertRound(`real-key round ${round}`);
  }
  await expect(page).toHaveURL("/");
  expect(api.gets).toBe(10);
  expect([...requests].sort()).toEqual([...Array(10).fill(`GET ${claudeTokenPath}`), ...Array(10).fill(`GET ${settingsPath}`)]);
});

test("TC-003 (#225) slow machine: Enter, ArrowUp at once focuses the last entry, Settings, in each of 5 rounds", async ({ page, context }) => {
  // TC-010 and TC-011 (#413): 5 synthetic rounds, then 5 real-key rounds.
  test.setTimeout(150_000);
  const api = await mockApi(context);
  const requests = await listReady(page);
  await throttleCpu(page, context);
  await menuTrigger(page).focus();
  const assertRound = async (round: string) => {
    await expectMenuOpen(page);
    await expect(page.getByRole("menuitem", { name: "Settings", exact: true }), `Settings focused in ${round}`).toBeFocused();
    await page.keyboard.press("Escape");
    await expectMenuClosed(page);
    await expect(page.locator("[role=dialog]:visible"), `no dialog in ${round}`).toHaveCount(0);
  };
  // Synthetic rounds: the regression check of focusEntryFromTrigger.
  for (let round = 1; round <= 5; round += 1) {
    await arrowKeyBeforeFocusMoves(page, "ArrowUp");
    await page.keyboard.press("Enter");
    await assertRound(`synthetic round ${round}`);
  }
  // Real-key rounds (#413): real keys pressed in quick succession, handled by Carbon.
  for (let round = 1; round <= 5; round += 1) {
    await page.keyboard.press("Enter");
    await page.keyboard.press("ArrowUp");
    await assertRound(`real-key round ${round}`);
  }
  await expect(page).toHaveURL("/");
  expect(requests).toEqual([]);
  expect(api.gets).toBe(0);
});

test("TC-005 (#225) ArrowDown and ArrowUp pressed once focus is on the first entry move focus by one step", async ({ page, context }) => {
  const api = await mockApi(context);
  await listReady(page);
  await menuTrigger(page).focus();
  const information = page.getByRole("menuitem", { name: "Information", exact: true });
  const settings = page.getByRole("menuitem", { name: "Settings", exact: true });
  const dialog = page.getByRole("dialog", { name: "Settings" });

  await page.keyboard.press("Enter");
  await expect(information).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await expect(settings).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(dialog).toBeVisible();
  await expect(page.getByRole("menuitem")).toHaveCount(0);
  await expect(sessionField(page)).toBeEnabled();
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await expectMenuClosed(page);

  // With two entries a second step would wrap back to Information.
  await page.keyboard.press("Enter");
  await expect(information).toBeFocused();
  await page.keyboard.press("ArrowUp");
  await expect(settings).toBeFocused();
  await page.keyboard.press("Escape");
  await expectMenuClosed(page);
  await expect(page.locator("[role=dialog]:visible")).toHaveCount(0);
  await expect(page).toHaveURL("/");
  expect(api.gets).toBe(1);
});

// Issue #419: renew the LeBoncoin session from Settings with a browser running on the server.
const renewHelp = "Opens LeBoncoin in a browser running on the server, where you complete any verification. The new session is saved automatically.";
const renewalInstructions = "Complete any verification LeBoncoin shows below.";
const renewedText = "LeBoncoin session renewed";
const warningSessions: { name: string; session: Session }[] = [
  { name: "rejected", session: { ...activeSession, lastAttempt: { outcome: "rejected", attemptedAt: "2026-10-03T20:00:00Z" } } },
  { name: "failed", session: { ...activeSession, lastAttempt: { outcome: "failed", attemptedAt: "2026-10-03T20:00:00Z" } } },
  { name: "expired", session: { ...activeSession, status: "expired", expiresAt: "2026-10-02T10:00:00Z" } },
  { name: "revoked", session: { ...activeSession, status: "revoked", revokedAt: "2026-10-03T21:00:00Z" } },
];
const rejectedSession = warningSessions[0].session;
const renewalFailures: { cause: string; message: string }[] = [
  { cause: "browser_start", message: "The server could not start a browser for the renewal. Try again later, or paste a session in Settings (for example one captured with the desktop helper)." },
  { cause: "unreachable", message: "LeBoncoin could not be reached from the server. Try again later, or paste a session in Settings (for example one captured with the desktop helper)." },
  { cause: "browser_lost", message: "The server browser stopped unexpectedly. Try again, or paste a session in Settings (for example one captured with the desktop helper)." },
  { cause: "time_limit", message: "The time limit of 10 minutes was reached before LeBoncoin gave a session. Start a renewal again, or paste a session in Settings (for example one captured with the desktop helper)." },
  { cause: "save_failed", message: "The session could not be saved. Try again, or paste a session in Settings (for example one captured with the desktop helper)." },
];
const elsewhereMessage = "A renewal was started elsewhere, for example in another tab or on another device. This one ended and saved nothing.";

function renewButton(page: Page) {
  return page.getByRole("dialog", { name: "Settings" }).getByRole("button", { name: /^Renew session/ });
}

function renewalCancelButton(page: Page) {
  return page.getByRole("dialog", { name: "Settings" }).getByRole("button", { name: /^Cancel.*LeBoncoin session/ });
}

function renewalView(page: Page) {
  return page.getByTestId("renewal-view");
}

function renewalSurface(page: Page) {
  return page.getByTestId("renewal-surface");
}

async function startRunningRenewal(page: Page) {
  await renewButton(page).click();
  await expect(renewalView(page)).toBeVisible();
  await expect(page.getByTestId("renewal-frame")).toBeVisible();
}

function sentEvents(api: Awaited<ReturnType<typeof mockApi>>) {
  return api.renewal.inputs.flat();
}

for (const { name, session } of warningSessions) {
  test(`TC-001 (#419) ${name} session: Renew session is offered next to the warning with its explanation`, async ({ page, context }) => {
    await mockApi(context, session);
    await page.goto("/");
    const dialog = await openLoaded(page);
    await expect(renewButton(page)).toBeVisible();
    await expect(renewButton(page)).toBeEnabled();
    await expect(dialog.getByText(renewHelp, { exact: true })).toBeVisible();
  });
}

for (const { name, session } of [
  { name: "no saved session", session: noSession },
  { name: "saved session never used", session: activeSession },
  { name: "last attempt accepted", session: { ...activeSession, lastAttempt: { outcome: "accepted", attemptedAt: timestamp } } },
]) {
  test(`TC-002 (#419) ${name}: no Renew session button`, async ({ page, context }) => {
    const api = await mockApi(context, session);
    await page.goto("/");
    const dialog = await openLoaded(page);
    await expect(dialog.getByRole("button", { name: /Renew session/ })).toHaveCount(0);
    await expect(dialog.getByText(renewHelp)).toHaveCount(0);
    expect(api.renewal.starts).toEqual([]);
  });
}

test("TC-003 (#419) Renew session shows progress, then the view with instructions, time left and Cancel, in the same page", async ({ page, context }) => {
  const api = await mockApi(context, rejectedSession);
  api.renewal.script = [{ state: "starting" }, { state: "starting" }, { state: "starting" }, { state: "running" }];
  const bodies: string[] = [];
  page.on("request", (request) => { bodies.push(request.postData() ?? ""); });
  await page.goto("/");
  const dialog = await openLoaded(page);
  await tokenField(page).fill(tokenU);
  await renewButton(page).click();
  await expect(dialog.getByRole("status").filter({ hasText: "Starting the server browser…" })).toBeVisible();
  await expect(renewalView(page)).toBeVisible();
  await expect(dialog.getByText(renewalInstructions)).toBeVisible();
  await expect(page.getByTestId("renewal-time-left")).toHaveText(/Time left: \d+:\d\d/);
  await expect(renewalCancelButton(page)).toBeVisible();
  expect(context.pages()).toHaveLength(1);
  expect(api.renewal.starts).toHaveLength(1);
  expect(bodies.join("\n")).not.toContain(tokenU);
});

test("TC-006 (#419) clicks, drags and typing in the view are sent as input and the next frame is shown", async ({ page, context }) => {
  const api = await mockApi(context, rejectedSession);
  await page.goto("/");
  await openLoaded(page);
  await page.evaluate(() => { (window as unknown as { notReloaded: boolean }).notReloaded = true; });
  await startRunningRenewal(page);
  const frame = page.getByTestId("renewal-frame");
  await expect(frame).toHaveAttribute("src", /\/renewals\/5f0c1a7e9b3d4c2e8a6b1d0f3c7e9a42\/frame\?n=1$/);
  const surface = renewalSurface(page);
  const box = (await surface.boundingBox())!;
  await surface.click({ position: { x: box.width / 2, y: box.height / 2 } });
  await expect.poll(() => sentEvents(api).map((event) => `${event.type}:${event.action}`)).toEqual(["mouse:down", "mouse:up"]);
  await page.mouse.move(box.x + 20, box.y + 20);
  await page.mouse.down();
  await page.mouse.move(box.x + 60, box.y + 20, { steps: 4 });
  await page.mouse.move(box.x + 100, box.y + 20, { steps: 4 });
  await page.mouse.up();
  await expect.poll(() => sentEvents(api).filter((event) => event.action === "up")).toHaveLength(2);
  const drag = sentEvents(api).slice(2).map((event) => event.action);
  expect(drag[0]).toBe("down");
  expect(drag).toContain("move");
  expect(drag[drag.length - 1]).toBe("up");
  await surface.focus();
  await page.keyboard.type("ab");
  await page.keyboard.press("Enter");
  await expect.poll(() => sentEvents(api).filter((event) => event.type !== "mouse").map((event) => event.text ?? event.key).join("")).toBe("abEnter");
  for (const event of sentEvents(api).filter((event) => event.type === "mouse")) {
    expect(event.x).toBeGreaterThanOrEqual(0);
    expect(event.x).toBeLessThanOrEqual(api.renewal.viewport.width);
    expect(event.y).toBeGreaterThanOrEqual(0);
    expect(event.y).toBeLessThanOrEqual(api.renewal.viewport.height);
  }
  await expect(frame).toHaveAttribute("src", /\/frame\?n=2$/);
  expect(await page.evaluate(() => (window as unknown as { notReloaded?: boolean }).notReloaded)).toBe(true);
});

test("TC-008 (#419) the renewal view has no username, password or address input of its own", async ({ page, context }) => {
  await mockApi(context, rejectedSession);
  await page.goto("/");
  await openLoaded(page);
  await startRunningRenewal(page);
  await expect(renewalView(page).locator("input[type=password]")).toHaveCount(0);
  await expect(renewalView(page).locator("input, textarea, select")).toHaveCount(0);
  await expect(renewalView(page).getByRole("textbox")).toHaveCount(0);
});

test("TC-015 (#419) a renewed state replaces the view by the success message with no further click", async ({ page, context }) => {
  const api = await mockApi(context, rejectedSession);
  api.renewal.script = [{ state: "starting" }, { state: "running" }, { state: "running" }, { state: "renewed" }];
  api.renewal.renewedSession = { ...activeSession, hint: "y7k2", revision: 8 };
  await page.goto("/");
  const dialog = await openLoaded(page);
  await renewButton(page).click();
  await expect(dialog.getByRole("status").filter({ hasText: renewedText })).toBeVisible();
  await expect(renewalView(page)).toHaveCount(0);
  await expect(dialog.getByText(sessionHint("y7k2"), { exact: true })).toBeVisible();
  await expect(renewButton(page)).toHaveCount(0);
  await expect(dialog.getByText(/rejected|failed|expired|revoked/)).toHaveCount(0);
  expect(api.renewal.inputs).toEqual([]);
});

test("TC-023 (#419) Cancel sends the cancel request and shows the previous hint, warning and Renew session", async ({ page, context }) => {
  const api = await mockApi(context, rejectedSession);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await startRunningRenewal(page);
  await renewalCancelButton(page).click();
  await expect.poll(() => api.renewal.cancels).toBe(1);
  await expect(renewalView(page)).toHaveCount(0);
  await expect(dialog.getByText(sessionHint("9f3a"), { exact: true })).toBeVisible();
  await expect(dialog.getByText(/LeBoncoin rejected this session on 03 Oct 2026, 20:00 UTC/)).toBeVisible();
  await expect(renewButton(page)).toBeVisible();
});

test("TC-023 (#419) closing Settings during a renewal sends the cancel request", async ({ page, context }) => {
  const api = await mockApi(context, rejectedSession);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await startRunningRenewal(page);
  await dialog.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(dialog).toBeHidden();
  await expect.poll(() => api.renewal.cancels).toBe(1);
});

test("TC-023 (#419) leaving the page during a renewal sends the cancel request", async ({ page, context }) => {
  const api = await mockApi(context, rejectedSession);
  await page.goto("/");
  await openLoaded(page);
  await startRunningRenewal(page);
  await page.evaluate(() => { window.dispatchEvent(new PageTransitionEvent("pagehide", { persisted: false })); });
  await expect(renewalView(page)).toBeVisible();
  await expect.poll(() => api.renewal.cancels).toBe(1);
});

test("TC-026 (#419) the time left is shown, then the time limit message", async ({ page, context }) => {
  const api = await mockApi(context, rejectedSession);
  const timeLimit = renewalFailures.find((failure) => failure.cause === "time_limit")!;
  api.renewal.script = [
    { state: "starting" },
    ...Array(4).fill({ state: "running", remainingSeconds: 125 }),
    ...Array(4).fill({ state: "running", remainingSeconds: 124 }),
    { state: "failed", cause: "time_limit", message: timeLimit.message },
  ];
  await page.goto("/");
  const dialog = await openLoaded(page);
  await renewButton(page).click();
  await expect(page.getByTestId("renewal-time-left")).toHaveText(/Time left: 2:0[45]/);
  const alert = dialog.getByRole("alert").filter({ hasText: "time limit" });
  await expect(alert).toBeVisible();
  await expect(alert).toContainText("Start a renewal again");
  await expect(renewalView(page)).toHaveCount(0);
});

for (const { cause, message } of renewalFailures) {
  test(`TC-028 (#419) ${cause} failure shows its message and offers Renew session again`, async ({ page, context }) => {
    const api = await mockApi(context, rejectedSession);
    api.renewal.script = [{ state: "starting" }, { state: "failed", cause, message }];
    await page.goto("/");
    let dialog = await openLoaded(page);
    await renewButton(page).click();
    await expect(dialog.getByRole("alert").filter({ hasText: message })).toBeVisible();
    await expect(dialog.getByText(renewedText)).toHaveCount(0);
    await expect(renewButton(page)).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(dialog).toBeHidden();
    dialog = await openLoaded(page);
    await expect(renewButton(page)).toBeVisible();
  });
}

test("TC-031 (#419) a renewal started elsewhere shows its message", async ({ page, context }) => {
  const api = await mockApi(context, rejectedSession);
  api.renewal.script = [{ state: "starting" }, { state: "running" }, { state: "failed", cause: "started_elsewhere", message: elsewhereMessage }];
  await page.goto("/");
  const dialog = await openLoaded(page);
  await renewButton(page).click();
  await expect(dialog.getByRole("alert").filter({ hasText: elsewhereMessage })).toBeVisible();
  await expect(renewalView(page)).toHaveCount(0);
});

test("TC-034 (#419) with the offer visible, pasting and saving a session still works", async ({ page, context }) => {
  const api = await mockApi(context, rejectedSession);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await expect(renewButton(page)).toBeVisible();
  await sessionField(page).fill(`datadome=${sessionN}`);
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([{ leboncoinSession: { value: `datadome=${sessionN}`, revision: 7 } }]);
  expect(api.renewal.starts).toEqual([]);
});

test("TC-034 (#419) with the offer visible, Remove session then Save still removes the session", async ({ page, context }) => {
  const api = await mockApi(context, rejectedSession);
  await page.goto("/");
  const dialog = await openLoaded(page);
  await expect(renewButton(page)).toBeVisible();
  await dialogButton(page, "Remove session").click();
  await expect(dialog.getByText(sessionPending, { exact: true })).toBeVisible();
  await saveButton(page).click();
  await expect(dialog).toBeHidden();
  expect(api.puts).toEqual([{ leboncoinSession: { remove: true, revision: 7 } }]);
  expect(api.renewal.starts).toEqual([]);
});

for (const width of [360, 320]) {
  test(`TC-035 (#419) at ${width} px the renewal fits without horizontal scrolling and the whole page is reachable`, async ({ page, context }) => {
    const api = await mockApi(context, rejectedSession);
    await page.setViewportSize({ width, height: 700 });
    await page.goto("/");
    await openLoaded(page);
    const noHorizontalScroll = () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);
    await startRunningRenewal(page);
    expect(await noHorizontalScroll()).toBe(true);
    const sent = api.renewal.starts[0] as { viewport: { width: number; height: number } };
    expect(sent.viewport.width).toBeGreaterThanOrEqual(320);
    expect(sent.viewport.width).toBeLessThanOrEqual(width);
    const surface = renewalSurface(page);
    await surface.scrollIntoViewIfNeeded();
    const box = (await surface.boundingBox())!;
    expect(box.x).toBeGreaterThanOrEqual(0);
    expect(box.x + box.width).toBeLessThanOrEqual(width);
    await surface.click({ position: { x: box.width / 2, y: Math.min(box.height / 2, 100) } });
    await page.mouse.move(box.x + 10, box.y + 10);
    await page.mouse.down();
    await page.mouse.move(box.x + 50, box.y + 10, { steps: 3 });
    await page.mouse.up();
    await surface.focus();
    await page.keyboard.type("x");
    const dialog = page.getByRole("dialog", { name: "Settings" });
    await dialog.getByRole("button", { name: "Scroll down" }).click();
    await dialog.getByRole("button", { name: "Scroll up" }).click();
    await expect.poll(() => sentEvents(api).filter((event) => event.action === "wheel").map((event) => event.deltaY)).toEqual([300, -300]);
    await expect.poll(() => sentEvents(api).filter((event) => event.type === "text").map((event) => event.text).join("")).toBe("x");
    expect(sentEvents(api).filter((event) => event.action === "down")).toHaveLength(2);
    expect(await noHorizontalScroll()).toBe(true);
    await renewalCancelButton(page).click();
    await expect.poll(() => api.renewal.cancels).toBe(1);
    expect(await noHorizontalScroll()).toBe(true);
  });
}

// Tabs forward until locator has the focus.
async function tabUntilFocused(page: Page, locator: ReturnType<Page["locator"]>, name: string) {
  for (let i = 0; i < 30; i += 1) {
    await page.keyboard.press("Tab");
    if (await locator.evaluate((element) => element === document.activeElement).catch(() => false)) return;
  }
  throw new Error(`Tab did not reach ${name}`);
}

test("TC-036 (#419) keyboard only: Renew session and Cancel are reachable and named, Tab leaves the view, states are announced", async ({ page, context }) => {
  const api = await mockApi(context, rejectedSession);
  api.renewal.script = [{ state: "starting" }, { state: "starting" }, { state: "running" }];
  await page.goto("/");
  await menuTrigger(page).focus();
  await page.keyboard.press("Enter");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Enter");
  const dialog = page.getByRole("dialog", { name: "Settings" });
  await expect(sessionField(page)).toBeEnabled();
  await expect(renewButton(page)).toHaveAccessibleName(/^Renew session.*LeBoncoin session/);
  await tabUntilFocused(page, renewButton(page), "Renew session");
  await page.keyboard.press("Enter");
  await expect(dialog.getByRole("status").filter({ hasText: "Starting the server browser…" })).toBeVisible();
  await expect(renewalSurface(page)).toBeVisible();
  await expect(renewalCancelButton(page)).toHaveAccessibleName(/^Cancel.*LeBoncoin session/);
  await tabUntilFocused(page, renewalSurface(page), "the renewal view");
  await page.keyboard.press("Tab");
  expect(await renewalSurface(page).evaluate((element) => element === document.activeElement)).toBe(false);
  await expectFocusInDialog(page);
  expect(sentEvents(api).filter((event) => event.key === "Tab" || event.key === "Escape")).toEqual([]);
  await tabUntilFocused(page, renewalCancelButton(page), "Cancel");
  api.renewal.script = [{ state: "renewed" }];
  await expect(dialog.getByRole("status").filter({ hasText: renewedText })).toBeVisible();
});

test("TC-036 (#419) a failure is announced in an alert", async ({ page, context }) => {
  const api = await mockApi(context, rejectedSession);
  const [failure] = renewalFailures;
  api.renewal.script = [{ state: "starting" }, { state: "failed", cause: failure.cause, message: failure.message }];
  await page.goto("/");
  const dialog = await openLoaded(page);
  await renewButton(page).focus();
  await page.keyboard.press("Enter");
  await expect(dialog.getByRole("alert").filter({ hasText: failure.message })).toBeVisible();
});

// Issue #414 (FR-APP-MENU-010): one Escape closes Settings and focus returns to the menu control every time.
// TC-008 (#414) is QA-SET-F01 run with --repeat-each=10; TC-010 (#414) is QA-SET-F01 itself, unchanged, with
// the default expect timeout; TC-011 and TC-012 (#414) are the whole suite and the other gates passing.
type Gated = { release: () => void };

function holdSettings(api: Awaited<ReturnType<typeof mockApi>>): Gated {
  const gated = { release: () => {} };
  api.getGate = new Promise<void>((resolve) => { gated.release = resolve; });
  return gated;
}

async function openSettingsByKeys(page: Page, pause = 0) {
  for (const key of ["Enter", "ArrowDown", "Enter"]) {
    await page.keyboard.press(key);
    if (pause) await page.waitForTimeout(pause);
  }
  await expect(page.getByRole("dialog", { name: "Settings" })).toBeVisible();
}

// Tab/Shift+Tab (at most 12 presses) until the focused dialog control matches.
async function focusDialogControl(page: Page, key: "Tab" | "Shift+Tab", label: RegExp) {
  for (let i = 0; i < 12; i += 1) {
    const focused = await page.evaluate(() => {
      const element = document.activeElement as HTMLElement | null;
      if (!element?.closest("[role=dialog]")) return "";
      const labelled = element.id ? document.querySelector(`label[for="${element.id}"]`)?.textContent ?? "" : "";
      return `${element.getAttribute("aria-label") ?? ""}|${labelled}|${element.textContent ?? ""}`;
    });
    if (label.test(focused)) return;
    await page.keyboard.press(key);
  }
  throw new Error(`no dialog control matching ${label} reached with ${key}`);
}

// TC-001 – TC-003 in sequence: loading, loaded, one Escape.
async function loadingLoadedEscapeRound(page: Page, api: Awaited<ReturnType<typeof mockApi>>, round: string) {
  const gate = holdSettings(api);
  await openSettingsByKeys(page);
  await expect(page.getByText("Loading settings…"), `loading in ${round}`).toBeVisible();
  await expectFocusInDialog(page);
  await expectTabbingStaysInDialog(page);
  gate.release();
  await expect(sessionField(page)).toBeEnabled();
  await expectFocusInDialog(page);
  await expectTabbingStaysInDialog(page);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog", { name: "Settings" })).toBeHidden();
  await expectMenuClosed(page);
}

test("TC-001 (#414) while Settings loads, focus enters the modal and stays inside it", async ({ page, context }) => {
  const api = await mockApi(context);
  await listReady(page);
  await menuTrigger(page).focus();
  const gate = holdSettings(api);
  await openSettingsByKeys(page);
  await expect(page.getByText("Loading settings…")).toBeVisible();
  await expectFocusInDialog(page);
  await expectTabbingStaysInDialog(page);
  gate.release();
});

test("TC-002 (#414) once Settings has loaded, focus stays inside the modal", async ({ page, context }) => {
  const api = await mockApi(context);
  await listReady(page);
  await menuTrigger(page).focus();
  const gate = holdSettings(api);
  await openSettingsByKeys(page);
  await expect(page.getByText("Loading settings…")).toBeVisible();
  gate.release();
  await expect(sessionField(page)).toBeEnabled();
  await expectFocusInDialog(page);
  await expectTabbingStaysInDialog(page);
});

test("TC-003 (#414) one Escape closes the loaded Settings and focuses the menu control", async ({ page, context }) => {
  const api = await mockApi(context);
  await listReady(page);
  await menuTrigger(page).focus();
  await loadingLoadedEscapeRound(page, api, "the only round");
});

test("TC-004 (#414) one Escape closes Settings from any control and focuses the menu control", async ({ page, context }) => {
  await mockApi(context, activeSession, savedToken);
  await listReady(page);
  await menuTrigger(page).focus();
  const controls: ["Tab" | "Shift+Tab", RegExp][] = [
    ["Tab", /\|LeBonCoin session\|/],
    ["Tab", /^\|\|Remove session$/],
    ["Shift+Tab", /^\|\|Cancel$/],
    ["Tab", /^\|\|Save$/],
    ["Shift+Tab", /^Close\|/],
  ];
  for (const [key, label] of controls) {
    await openSettingsByKeys(page);
    await expect(sessionField(page)).toBeEnabled();
    await focusDialogControl(page, key, label);
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog", { name: "Settings" }), `closed from ${label}`).toBeHidden();
    await expectMenuClosed(page);
  }
});

test("TC-005 (#414) on a load error focus stays in Settings and one Escape focuses the menu control", async ({ page, context }) => {
  const api = await mockApi(context);
  api.getError = true;
  await listReady(page);
  await menuTrigger(page).focus();
  await openSettingsByKeys(page);
  await expect(page.getByText("Could not load settings")).toBeVisible();
  await expectFocusInDialog(page);
  await expectTabbingStaysInDialog(page);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog", { name: "Settings" })).toBeHidden();
  await expectMenuClosed(page);
});

test("TC-006 (#414) Escape while Settings loads closes it and focuses the menu control", async ({ page, context }) => {
  const api = await mockApi(context);
  await listReady(page);
  await menuTrigger(page).focus();
  const gate = holdSettings(api);
  await openSettingsByKeys(page);
  await expect(page.getByText("Loading settings…")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog", { name: "Settings" })).toBeHidden();
  await expectMenuClosed(page);
  gate.release();
});

test("TC-007 (#414) slow machine: focus returns to the menu control in each of 5 rounds", async ({ page, context }) => {
  test.setTimeout(120_000);
  const api = await mockApi(context);
  await listReady(page);
  await throttleCpu(page, context);
  await menuTrigger(page).focus();
  for (let round = 1; round <= 5; round += 1) {
    await loadingLoadedEscapeRound(page, api, `round ${round}`);
    await expect(page.locator("[role=dialog]:visible"), `no dialog after round ${round}`).toHaveCount(0);
  }
});

test("TC-009 (#414) keys pressed at once or with pauses end with the menu control focused", async ({ page, context }) => {
  await mockApi(context);
  await listReady(page);
  await menuTrigger(page).focus();
  for (const pause of [0, 150]) {
    await openSettingsByKeys(page, pause);
    await expect(sessionField(page)).toBeEnabled();
    if (pause) await page.waitForTimeout(pause);
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog", { name: "Settings" }), `closed with pause ${pause}`).toBeHidden();
    await expectMenuClosed(page);
  }
});
