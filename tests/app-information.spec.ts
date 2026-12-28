import { expect, test, type BrowserContext, type Locator, type Page, type Route } from "@playwright/test";

// FR-APP-INFO-001..014. Synthetic session data only.
type SessionReply = { status: number; json: unknown; delayMs?: number; gate?: Promise<void> };

// The app calls the session endpoint at startup (twice in development, under React StrictMode).
// Tests that need later replies load the page first, then set state.replies and reset state.sessionCalls.
async function mockApi(context: BrowserContext, replies: SessionReply[]) {
  const state = { sessionCalls: 0, replies };
  await context.route("**/*", async (route) => {
    const url = new URL(route.request().url());
    if (url.origin !== "http://127.0.0.1:4173") return route.abort();
    if (!url.pathname.startsWith("/api/")) return route.continue();
    if (url.pathname === "/api/v1/auth/session") {
      const reply = state.replies[Math.min(state.sessionCalls, state.replies.length - 1)];
      state.sessionCalls += 1;
      if (reply.delayMs) await new Promise((resolve) => setTimeout(resolve, reply.delayMs));
      if (reply.gate) await reply.gate;
      return route.fulfill({ status: reply.status, json: reply.json });
    }
    if (url.pathname === "/api/v1/items") return route.fulfill({ json: { items: [] } });
    if (url.pathname === "/api/v1/amazon-searches") return route.fulfill({ json: { searches: [], amazonRequests: [] } });
    if (url.pathname === "/api/v1/admin/users") return route.fulfill({ json: { users: [] } });
    // Issue #225: the Settings modal loads both secrets' state.
    if (url.pathname === "/api/v1/settings/leboncoin-session") {
      return route.fulfill({ json: { session: { saved: false, hint: null, revision: 0, updatedAt: null, status: "none", expiresAt: null, revokedAt: null, lastAttempt: null } } });
    }
    if (url.pathname === "/api/v1/settings/claude-token") {
      return route.fulfill({ json: { claudeToken: { saved: false, hint: null, updatedAt: null, lastRejectedAt: null } } });
    }
    return route.fulfill({ status: 500, json: { error: { code: "UNEXPECTED", message: url.pathname } } });
  });
  return state;
}

const version = "v20261109200945";
const openSession = { status: 200, json: { mode: "open", user: null, version } };
const userSession = { status: 200, json: { mode: "protected", user: { username: "alice", role: "user" }, version } };
const adminSession = { status: 200, json: { mode: "protected", user: { username: "admin", role: "admin" }, version } };
const failure = { status: 500, json: { error: { code: "INTERNAL", message: "boom" } } };
// Issue #277 (FR-ACCOUNT-001): the menu entries of a logged-in user and of the administrator.
const userMenuEntries = ["Information", "Settings", "Change password", "Log out everywhere", "Log out"];
const adminMenuEntries = ["Information", "Change password", "Log out"];

async function openInformation(page: Page) {
  await page.getByRole("button", { name: "Application menu", exact: true }).click();
  await page.getByRole("menuitem", { name: "Information", exact: true }).click();
  return page.getByRole("dialog", { name: "Information" });
}

test("regular user sees Information with Settings and Log out, and the modal shows username and version", async ({ page, context }) => {
  await mockApi(context, [userSession]);
  await page.goto("/");
  await page.getByRole("button", { name: "Application menu", exact: true }).click();
  await expect(page.getByRole("menuitem")).toHaveText(userMenuEntries);
  await page.getByRole("menuitem", { name: "Information", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Information" });
  await expect(dialog).toContainText("Username");
  await expect(dialog).toContainText("alice");
  await expect(dialog).toContainText(version);
  await expect(dialog).not.toContainText("@");
  expect(new URL(page.url()).pathname).toBe("/");
});

test("administrator sees Information and Log out", async ({ page, context }) => {
  await mockApi(context, [adminSession]);
  await page.goto("/");
  await page.getByRole("button", { name: "Application menu", exact: true }).click();
  await expect(page.getByRole("menuitem")).toHaveText(adminMenuEntries);
  await page.getByRole("menuitem", { name: "Information", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Information" });
  await expect(dialog).toContainText("admin");
  await expect(dialog).toContainText(version);
});

test("open mode shows only the version", async ({ page, context }) => {
  await mockApi(context, [openSession]);
  await page.goto("/");
  const dialog = await openInformation(page);
  await expect(dialog).toContainText(version);
  await expect(dialog).not.toContainText("Username");
});

test("REV-002: ended session shows no stale username and returns to the login page", async ({ page, context }) => {
  const ended = { status: 200, json: { mode: "protected", user: null, version } };
  const api = await mockApi(context, [userSession]);
  await page.goto("/");
  await expect(page.getByRole("button", { name: "Application menu", exact: true })).toBeVisible();
  api.replies = [ended];
  await page.getByRole("button", { name: "Application menu", exact: true }).click();
  await page.getByRole("menuitem", { name: "Information", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Log in to Price follower" })).toBeVisible();
  await expect(page.getByText("alice")).toHaveCount(0);
});

test("loading indicator while the version is pending", async ({ page, context }) => {
  await mockApi(context, [openSession, { ...openSession, delayMs: 1500 }]);
  await page.goto("/");
  const dialog = await openInformation(page);
  await expect(dialog.getByText("Loading version")).toBeVisible();
  await expect(dialog).toContainText(version);
});

test("failure shows an error and reopening retries", async ({ page, context }) => {
  const api = await mockApi(context, [openSession]);
  await page.goto("/");
  await expect(page.getByRole("button", { name: "Application menu", exact: true })).toBeVisible();
  api.replies = [failure, openSession];
  api.sessionCalls = 0;
  const dialog = await openInformation(page);
  await expect(dialog.getByText("The version could not be loaded.")).toBeVisible();
  await expect(dialog).not.toContainText(version);
  await dialog.getByRole("button", { name: "Close", exact: true }).first().click();
  await expect(dialog).toBeHidden();
  const reopened = await openInformation(page);
  await expect(reopened).toContainText(version);
  expect(api.sessionCalls).toBe(2);
});

test("Close button, close icon and Escape close the modal and return focus to the menu", async ({ page, context }) => {
  await mockApi(context, [openSession]);
  await page.goto("/");
  const menu = page.getByRole("button", { name: "Application menu", exact: true });
  const information = page.getByRole("dialog", { name: "Information" });
  const footerClose = information.locator(".cds--modal-footer").getByRole("button", { name: "Close" });
  const iconClose = information.locator(".cds--modal-close");
  for (const close of [() => footerClose.click(), () => iconClose.click(), () => page.keyboard.press("Escape")]) {
    const dialog = await openInformation(page);
    await expect(dialog).toContainText(version);
    await close();
    await expect(dialog).toBeHidden();
    await expect(menu).toBeFocused();
  }
});

test("keyboard opens the entry and focus stays inside the modal", async ({ page, context }) => {
  await mockApi(context, [openSession]);
  await page.goto("/");
  const menu = page.getByRole("button", { name: "Application menu", exact: true });
  await menu.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("menuitem", { name: "Information", exact: true })).toBeFocused();
  await page.keyboard.press("Enter");
  const dialog = page.getByRole("dialog", { name: "Information" });
  await expect(dialog).toContainText(version);
  // The Carbon modal moves focus inside only once it has opened; tabbing earlier starts from the menu.
  await expect.poll(() => dialog.evaluate((element) => element.contains(document.activeElement))).toBe(true);
  for (let i = 0; i < 4; i += 1) {
    await page.keyboard.press("Tab");
    expect(await dialog.evaluate((element) => element.contains(document.activeElement))).toBe(true);
  }
});

test("at 400 px a long username wraps without horizontal scrolling", async ({ page, context }) => {
  const longName = "a".repeat(32);
  await mockApi(context, [{ status: 200, json: { mode: "protected", user: { username: longName, role: "user" }, version } }]);
  await page.setViewportSize({ width: 400, height: 800 });
  await page.goto("/");
  const dialog = await openInformation(page);
  await expect(dialog).toContainText(longName);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  const box = await dialog.boundingBox();
  expect(box && box.x >= 0 && box.x + box.width <= 400).toBe(true);
});

// Issue #215 (FR-APP-MENU-007, FR-APP-INFO-014): keys pressed without waiting.
async function throttleCpu(page: Page, context: BrowserContext) {
  const cdp = await context.newCDPSession(page);
  await cdp.send("Emulation.setCPUThrottlingRate", { rate: 6 });
}

// Records every element that gets focus outside the dialog of the visible modal; the list must stay empty.
// The record starts empty at each call.
async function recordFocusOutsideModal(page: Page) {
  await page.evaluate(() => {
    const record = window as unknown as { focusOutsideModal?: string[] };
    const installed = record.focusOutsideModal !== undefined;
    record.focusOutsideModal = [];
    if (installed) return;
    document.addEventListener("focusin", (event) => {
      const dialog = document.querySelector(".cds--modal.is-visible [role='dialog']");
      const target = event.target as Element;
      if (dialog && !dialog.contains(target)) record.focusOutsideModal!.push(target.outerHTML.slice(0, 120));
    }, true);
  });
}

function focusOutsideModal(page: Page) {
  return page.evaluate(() => (window as unknown as { focusOutsideModal: string[] }).focusOutsideModal);
}

async function openInformationWithKeyboard(page: Page) {
  await page.getByRole("button", { name: "Application menu", exact: true }).focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("menuitem", { name: "Information", exact: true })).toBeFocused();
  await page.keyboard.press("Enter");
  const dialog = page.getByRole("dialog", { name: "Information" });
  await expect(dialog).toBeVisible();
  await expect.poll(() => dialog.evaluate((element) => element.contains(document.activeElement))).toBe(true);
  await recordFocusOutsideModal(page);
  return dialog;
}

// Numbers the dialog's tabbable controls in document order and returns their count.
function numberTabbables(dialog: Locator) {
  return dialog.evaluate((element) => {
    element.querySelectorAll("[data-tab-position]").forEach((control) => control.removeAttribute("data-tab-position"));
    const controls = [...element.querySelectorAll<HTMLElement>("a[href], button, input, select, textarea, [tabindex]")].filter((control) =>
      control.tabIndex >= 0 && !control.matches(":disabled") && control.getClientRects().length > 0 && getComputedStyle(control).visibility !== "hidden");
    controls.forEach((control, position) => control.setAttribute("data-tab-position", String(position)));
    return controls.length;
  });
}

// One synchronous read, no retry: the position of the focused control, -1 for another element inside
// the dialog, null when focus is outside the dialog.
function focusPosition(dialog: Locator) {
  return dialog.evaluate((element) => {
    if (!element.contains(document.activeElement)) return null;
    return Number(document.activeElement?.getAttribute("data-tab-position") ?? -1);
  });
}

// Presses the keys and checks after each one that focus is on the next (Tab) or previous (Shift+Tab)
// control, wrapping at both ends. Fast mode checks right after the press; slow mode waits for the focus.
async function pressAndFollow(page: Page, dialog: Locator, keys: string[], count: number, start: number, slow = false) {
  let position = start;
  for (const [index, key] of keys.entries()) {
    await page.keyboard.press(key);
    position = (position + (key === "Tab" ? 1 : count - 1)) % count;
    if (slow) await expect.poll(() => focusPosition(dialog), `focus after key ${index + 1} (${key})`).toBe(position);
    else expect(await focusPosition(dialog), `focus right after key ${index + 1} (${key})`).toBe(position);
  }
  return position;
}

async function startPosition(dialog: Locator) {
  const count = await numberTabbables(dialog);
  expect(count).toBeGreaterThanOrEqual(2);
  const start = (await focusPosition(dialog)) ?? -1;
  expect(start).toBeGreaterThanOrEqual(0);
  return { count, start };
}

test("TC-001 (#215) regular user: Escape at once after Enter or Space closes the menu", async ({ page, context }) => {
  await mockApi(context, [userSession]);
  await page.goto("/");
  const menu = page.getByRole("button", { name: "Application menu", exact: true });
  await expect(menu).toBeVisible();
  await page.waitForLoadState("networkidle");
  const requests: string[] = [];
  page.on("request", (request) => {
    if (new URL(request.url()).pathname.startsWith("/api/")) requests.push(request.url());
  });
  await menu.focus();
  for (const open of ["Enter", "Space"]) {
    await page.keyboard.press(open);
    await page.keyboard.press("Escape");
    await expect(page.getByRole("menuitem")).toHaveCount(0);
    await expect(menu).toBeFocused();
    await expect(menu).toHaveAttribute("aria-expanded", "false");
  }
  await page.keyboard.press("Enter");
  await expect(page.getByRole("menuitem")).toHaveText(userMenuEntries);
  await expect(page.getByRole("menuitem", { name: "Information", exact: true })).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("menuitem")).toHaveCount(0);
  await expect(menu).toBeFocused();
  await expect(menu).toHaveAttribute("aria-expanded", "false");
  await expect(page).toHaveURL("/");
  expect(requests).toEqual([]);
});

// Issue #225 (FR-APP-MENU-009): a regular user's page is ready, then every API request is recorded,
// the CPU throttled and the menu control focused.
async function userMenuReady(page: Page, context: BrowserContext) {
  await mockApi(context, [userSession]);
  await page.goto("/");
  const menu = page.getByRole("button", { name: "Application menu", exact: true });
  await expect(menu).toBeVisible();
  await page.waitForLoadState("networkidle");
  const requests: string[] = [];
  page.on("request", (request) => {
    const url = new URL(request.url());
    if (url.pathname.startsWith("/api/")) requests.push(`${request.method()} ${url.pathname}`);
  });
  await throttleCpu(page, context);
  await menu.focus();
  return { menu, requests };
}

// Carbon focuses the first entry before the next Playwright key arrives, so the arrow key is sent to
// the trigger as it loses focus to Carbon's move into the open, placed menu.
async function arrowKeyBeforeFocusMoves(menu: Locator, key: "ArrowDown" | "ArrowUp") {
  await menu.evaluate((trigger, key) => {
    trigger.addEventListener("blur", () => {
      trigger.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
    }, { once: true });
  }, key);
}

test("TC-002 (#225) slow machine, regular user: Enter, ArrowDown, Enter at once opens Settings in each of 5 rounds", async ({ page, context }) => {
  // TC-010 and TC-011 (#413): 5 synthetic rounds, then 5 real-key rounds.
  test.setTimeout(150_000);
  const { menu, requests } = await userMenuReady(page, context);
  const settings = page.getByRole("dialog", { name: "Settings" });
  const assertRound = async (round: string) => {
    await expect(settings, `Settings opened in ${round}`).toBeVisible();
    await expect(page.locator("[role=dialog]:visible"), `one dialog in ${round}`).toHaveCount(1);
    await expect(page.getByRole("menuitem"), `menu closed behind Settings in ${round}`).toHaveCount(0);
    await expect(settings.getByRole("textbox", { name: "LeBonCoin session" }), `session field enabled in ${round}`).toBeEnabled();
    await page.keyboard.press("Escape");
    await expect(settings, `Settings closed in ${round}`).toBeHidden();
    await expect(menu, `menu control focused after ${round}`).toBeFocused();
    await expect(menu, `menu closed after ${round}`).toHaveAttribute("aria-expanded", "false");
  };
  // Synthetic rounds: the regression check of focusEntryFromTrigger.
  for (let round = 1; round <= 5; round += 1) {
    await arrowKeyBeforeFocusMoves(menu, "ArrowDown");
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
  expect([...requests].sort()).toEqual([
    ...Array(10).fill("GET /api/v1/settings/claude-token"),
    ...Array(10).fill("GET /api/v1/settings/leboncoin-session"),
  ]);
  expect(requests.some((request) => request.includes("logout")), "no logout request").toBe(false);
  await page.keyboard.press("Enter");
  await expect(page.getByRole("menuitem")).toHaveText(userMenuEntries);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("menuitem")).toHaveCount(0);
  await expect(menu).toBeFocused();
  await expect(page).toHaveURL("/");
});

test("TC-004 (#225) slow machine, regular user: Enter, ArrowUp at once focuses Log out in each of 5 rounds", async ({ page, context }) => {
  // TC-010 and TC-011 (#413): 5 synthetic rounds, then 5 real-key rounds.
  test.setTimeout(150_000);
  const { menu, requests } = await userMenuReady(page, context);
  const assertRound = async (round: string) => {
    await expect(page.getByRole("menuitem"), `menu entries in ${round}`).toHaveText(userMenuEntries);
    await expect(menu, `menu open in ${round}`).toHaveAttribute("aria-expanded", "true");
    await expect(page.getByRole("menuitem", { name: "Log out", exact: true }), `Log out focused in ${round}`).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(page.getByRole("menuitem"), `menu closed after ${round}`).toHaveCount(0);
    await expect(menu, `menu control focused after ${round}`).toBeFocused();
    await expect(menu, `menu control collapsed after ${round}`).toHaveAttribute("aria-expanded", "false");
  };
  // Synthetic rounds: the regression check of focusEntryFromTrigger.
  for (let round = 1; round <= 5; round += 1) {
    await arrowKeyBeforeFocusMoves(menu, "ArrowUp");
    await page.keyboard.press("Enter");
    await assertRound(`synthetic round ${round}`);
  }
  // Real-key rounds (#413): real keys pressed in quick succession, handled by Carbon.
  for (let round = 1; round <= 5; round += 1) {
    await page.keyboard.press("Enter");
    await page.keyboard.press("ArrowUp");
    await assertRound(`real-key round ${round}`);
  }
  expect(requests).toEqual([]);
  await expect(page).toHaveURL("/");
});

const tabCases = [
  { name: "open mode", session: openSession },
  { name: "regular user", session: userSession },
  { name: "administrator", session: adminSession },
  { name: "open mode at 400 px", session: openSession, width: 400 },
  { name: "slow machine", session: openSession, slow: true },
];

for (const { name, session, width, slow } of tabCases) {
  test(`TC-004 (#215) ${name}: Tab pressed repeatedly with no wait stays inside and wraps to the first control`, async ({ page, context }) => {
    test.setTimeout(90_000);
    await mockApi(context, [session]);
    if (width) await page.setViewportSize({ width, height: 800 });
    await page.goto("/");
    await expect(page.getByRole("button", { name: "Application menu", exact: true })).toBeVisible();
    if (slow) await throttleCpu(page, context);
    // Close and reopen between rounds; the slow machine repeats the sequence 5 times.
    for (let round = 0; round < (slow ? 5 : 2); round += 1) {
      const dialog = await openInformationWithKeyboard(page);
      await expect(dialog).toContainText(version);
      const { count, start } = await startPosition(dialog);
      await pressAndFollow(page, dialog, Array(2 * count + 1).fill("Tab"), count, start);
      expect(await focusOutsideModal(page)).toEqual([]);
      await dialog.locator(".cds--modal-footer").getByRole("button", { name: "Close" }).click();
      await expect(dialog).toBeHidden();
    }
  });
}

for (const slow of [false, true]) {
  test(`TC-005 (#215) Shift+Tab from the first control goes directly to the last control${slow ? " on a slow machine" : ""}`, async ({ page, context }) => {
    test.setTimeout(90_000);
    await mockApi(context, [openSession]);
    await page.goto("/");
    await expect(page.getByRole("button", { name: "Application menu", exact: true })).toBeVisible();
    if (slow) await throttleCpu(page, context);
    const dialog = await openInformationWithKeyboard(page);
    await expect(dialog).toContainText(version);
    const { count } = await startPosition(dialog);
    for (let round = 0; round < (slow ? 5 : 1); round += 1) {
      await dialog.locator('[data-tab-position="0"]').focus();
      expect(await focusPosition(dialog)).toBe(0);
      const last = await pressAndFollow(page, dialog, ["Shift+Tab"], count, 0);
      expect(last).toBe(count - 1);
      const end = await pressAndFollow(page, dialog, Array(count).fill("Shift+Tab"), count, last);
      await pressAndFollow(page, dialog, ["Tab", "Tab", "Shift+Tab", "Shift+Tab", "Shift+Tab"], count, end);
    }
    expect(await focusOutsideModal(page)).toEqual([]);
  });
}

test("TC-006 (#215) focus stays inside while the version is loading and when it arrives during tabbing", async ({ page, context }) => {
  const api = await mockApi(context, [openSession]);
  await page.goto("/");
  await expect(page.getByRole("button", { name: "Application menu", exact: true })).toBeVisible();
  await page.waitForLoadState("networkidle");
  let release!: () => void;
  api.replies = [{ ...openSession, gate: new Promise<void>((resolve) => { release = resolve; }) }];
  api.sessionCalls = 0;
  const dialog = await openInformationWithKeyboard(page);
  await expect(dialog.getByText("Loading version")).toBeVisible();
  const { count, start } = await startPosition(dialog);
  const keys = [...Array(count + 1).fill("Tab"), ...Array(count + 1).fill("Shift+Tab")];
  const fastEnd = await pressAndFollow(page, dialog, keys, count, start);
  await expect(dialog.getByText("Loading version")).toBeVisible();
  await dialog.locator(`[data-tab-position="${start}"]`).focus();
  expect(await pressAndFollow(page, dialog, keys, count, start, true)).toBe(fastEnd);
  expect(await focusOutsideModal(page)).toEqual([]);

  let position = await pressAndFollow(page, dialog, ["Tab", "Tab"], count, fastEnd);
  release();
  for (let presses = 0; presses < 200 && !(await dialog.textContent())?.includes(version); presses += 1) {
    position = await pressAndFollow(page, dialog, ["Tab"], count, position);
  }
  await expect(dialog).toContainText(version);
  await expect(dialog.getByText("Loading version")).toHaveCount(0);
  await pressAndFollow(page, dialog, [...Array(count + 1).fill("Tab"), ...Array(count + 1).fill("Shift+Tab")], count, position);
  expect(await focusOutsideModal(page)).toEqual([]);
});

test("TC-006 (#215) focus stays inside when the version could not be loaded", async ({ page, context }) => {
  const api = await mockApi(context, [openSession]);
  await page.goto("/");
  await expect(page.getByRole("button", { name: "Application menu", exact: true })).toBeVisible();
  await page.waitForLoadState("networkidle");
  api.replies = [failure];
  api.sessionCalls = 0;
  const dialog = await openInformationWithKeyboard(page);
  await expect(dialog.getByText("The version could not be loaded.")).toBeVisible();
  const { count, start } = await startPosition(dialog);
  const keys = [...Array(count + 1).fill("Tab"), ...Array(count + 1).fill("Shift+Tab")];
  const fastEnd = await pressAndFollow(page, dialog, keys, count, start);
  await dialog.locator(`[data-tab-position="${start}"]`).focus();
  expect(await pressAndFollow(page, dialog, keys, count, start, true)).toBe(fastEnd);
  await expect(dialog.getByText("The version could not be loaded.")).toBeVisible();
  expect(await focusOutsideModal(page)).toEqual([]);
});

test("TC-007 (#215) closing after fast tabbing returns focus to the menu control", async ({ page, context }) => {
  test.setTimeout(90_000);
  await mockApi(context, [openSession]);
  await page.goto("/");
  const menu = page.getByRole("button", { name: "Application menu", exact: true });
  const emptyList = page.getByRole("heading", { name: "No items tracked yet" });
  await expect(emptyList).toBeVisible();
  const information = page.getByRole("dialog", { name: "Information" });
  const footerClose = information.locator(".cds--modal-footer").getByRole("button", { name: "Close" });
  const iconClose = information.locator(".cds--modal-close");
  const closers = [() => page.keyboard.press("Escape"), () => footerClose.click(), () => iconClose.click()];
  for (let round = 0; round < 3; round += 1) {
    for (const close of closers) {
      const dialog = await openInformationWithKeyboard(page);
      const count = await numberTabbables(dialog);
      expect(count).toBeGreaterThanOrEqual(2);
      for (let presses = 0; presses <= count; presses += 1) await page.keyboard.press("Tab");
      await close();
      await expect(dialog).toBeHidden();
      await expect(menu).toBeFocused();
      await expect(page.getByRole("menuitem")).toHaveCount(0);
      await expect(page).toHaveURL("/");
      await expect(emptyList).toBeVisible();
      expect(await focusOutsideModal(page)).toEqual([]);
    }
  }
});

// Issue #277: account management (FR-ACCOUNT-001..022). Synthetic accounts and passwords only.

type AccountReply = { status: number; json?: unknown } | "hold" | "network";
type AccountUser = { username: string; lastLoginAt: string | null; mustChangePassword: boolean };
type AccountOptions = {
  user?: { username: string; role: "user" | "admin"; mustChangePassword?: boolean } | null;
  loginUser?: { username: string; role: "user" | "admin"; mustChangePassword: boolean };
  users?: AccountUser[];
  itemsStatus?: number;
};

// Requests held by "hold" replies are answered by the test or aborted after it, so that none
// reaches the dev server proxy (which has no backend).
const accountHeld: Route[] = [];
test.afterEach(async () => {
  await Promise.all(accountHeld.splice(0).map((route) => route.abort().catch(() => {})));
});

const temporaryPassword = "Synthetic-Temp-0123456789";
const resetTemporaryPassword = "Synthetic-Reset-987654321";
const unreachable = "The server could not be reached.";
const apiError = (status: number, code: string, message: string) => ({ status, json: { error: { code, message } } });

async function mockAccountApi(context: BrowserContext, options: AccountOptions = {}) {
  const state = {
    user: options.user === undefined ? { username: "alice", role: "user" as const, mustChangePassword: false } : options.user,
    users: options.users ?? [],
    itemsStatus: options.itemsStatus ?? 200,
    replies: {} as Record<string, AccountReply[]>,
    recorded: [] as string[],
    held: [] as Route[],
  };
  const answer = async (route: Route, key: string, fallback: () => Promise<void>) => {
    const reply = state.replies[key]?.shift();
    if (reply === undefined) return fallback();
    if (reply === "hold") {
      state.held.push(route);
      accountHeld.push(route);
      return;
    }
    if (reply === "network") return route.abort();
    return route.fulfill({ status: reply.status, json: reply.json });
  };
  await context.route("**/*", async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    if (url.origin !== "http://127.0.0.1:4173") return route.abort();
    if (!url.pathname.startsWith("/api/")) return route.continue();
    const path = url.pathname;
    const key = `${request.method()} ${path}`;
    state.recorded.push(key);
    const adminUser = path.match(/^\/api\/v1\/admin\/users\/([^/]+)(?:\/(reset-password|end-sessions))?$/);
    if (key === "GET /api/v1/auth/session") {
      return route.fulfill({ json: { mode: "protected", user: state.user, version } });
    }
    if (key === "POST /api/v1/auth/login") {
      state.user = options.loginUser ?? { username: "alice", role: "user", mustChangePassword: false };
      return route.fulfill({ json: { user: state.user } });
    }
    if (key === "POST /api/v1/auth/logout" || key === "POST /api/v1/auth/logout-all") {
      return answer(route, key, async () => {
        state.user = null;
        await route.fulfill({ status: 204 });
      });
    }
    if (key === "POST /api/v1/auth/password") {
      return answer(route, key, async () => {
        if (state.user) state.user = { ...state.user, mustChangePassword: false };
        await route.fulfill({ status: 204 });
      });
    }
    if (path === "/api/v1/items" || path.startsWith("/api/v1/items/")) {
      if (state.itemsStatus === 401) {
        state.user = null;
        return route.fulfill(apiError(401, "AUTH_REQUIRED", "Log in to continue."));
      }
      if (path === "/api/v1/items") return route.fulfill({ json: { items: [] } });
    }
    if (path === "/api/v1/amazon-searches") return route.fulfill({ json: { searches: [], amazonRequests: [] } });
    if (path === "/api/v1/settings/leboncoin-session") {
      return route.fulfill({ json: { session: { saved: false, hint: null, revision: 0, updatedAt: null, status: "none", expiresAt: null, revokedAt: null, lastAttempt: null } } });
    }
    if (path === "/api/v1/settings/claude-token") {
      return route.fulfill({ json: { claudeToken: { saved: false, hint: null, updatedAt: null, lastRejectedAt: null } } });
    }
    if (key === "GET /api/v1/admin/users") return answer(route, key, () => route.fulfill({ json: { users: state.users } }));
    if (key === "POST /api/v1/admin/users") {
      return answer(route, key, async () => {
        const user = { username: String(request.postDataJSON().username), lastLoginAt: null, mustChangePassword: true };
        state.users.push(user);
        await route.fulfill({ status: 201, json: { user, temporaryPassword } });
      });
    }
    if (adminUser) {
      const username = decodeURIComponent(adminUser[1]);
      const action = adminUser[2] ? `POST ${adminUser[2]}` : request.method();
      return answer(route, action, async () => {
        const index = state.users.findIndex((candidate) => candidate.username === username);
        if (index < 0) return route.fulfill(apiError(404, "USER_NOT_FOUND", "This user no longer exists."));
        if (action === "POST reset-password") {
          state.users[index] = { ...state.users[index], mustChangePassword: true };
          return route.fulfill({ json: { user: state.users[index], temporaryPassword: resetTemporaryPassword } });
        }
        if (action === "DELETE") state.users.splice(index, 1);
        return route.fulfill({ status: 204 });
      });
    }
    return route.fulfill({ status: 500, json: { error: { code: "UNEXPECTED", message: path } } });
  });
  return state;
}

const count = (recorded: string[], key: string) => recorded.filter((entry) => entry === key).length;

async function openChangePassword(page: Page) {
  await page.getByRole("button", { name: "Application menu", exact: true }).click();
  await page.getByRole("menuitem", { name: "Change password", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Change password" });
  await expect(dialog).toBeVisible();
  return dialog;
}

// The field wrapper of a labelled password field, which also holds its helper or error text.
function passwordField(scope: Locator, label: string) {
  return scope.locator(".cds--text-input-wrapper").filter({ hasText: new RegExp(`^${label}`) });
}

async function fillPasswords(scope: Locator, current: string, next: string, confirmation = next) {
  await scope.getByLabel("Current password", { exact: true }).fill(current);
  await scope.getByLabel("New password", { exact: true }).fill(next);
  await scope.getByLabel("Confirm new password", { exact: true }).fill(confirmation);
}

const adminAccount = { username: "admin", role: "admin" as const, mustChangePassword: false };
const aliceRow = { username: "alice", lastLoginAt: "2026-12-20T10:00:00Z", mustChangePassword: true };
const bobRow = { username: "bob", lastLoginAt: null, mustChangePassword: false };

function userRow(page: Page, username: string) {
  return page.getByRole("table", { name: "Users" }).locator("tbody tr").filter({ has: page.locator('td[data-label="Username"]', { hasText: new RegExp(`^${username}$`) }) });
}

test("TC-028 (#277) menu entries of a user, the administrator and open mode", async ({ page, context }) => {
  await mockAccountApi(context);
  await page.goto("/");
  await page.getByRole("button", { name: "Application menu", exact: true }).click();
  await expect(page.getByRole("menuitem")).toHaveText(["Information", "Settings", "Change password", "Log out everywhere", "Log out"]);
  await page.keyboard.press("Escape");

  const admin = await context.newPage();
  await context.unrouteAll({ behavior: "ignoreErrors" });
  await mockAccountApi(context, { user: adminAccount });
  await admin.goto("/");
  await admin.getByRole("button", { name: "Application menu", exact: true }).click();
  await expect(admin.getByRole("menuitem")).toHaveText(["Information", "Change password", "Log out"]);
  await admin.close();

  const open = await context.newPage();
  await context.unrouteAll({ behavior: "ignoreErrors" });
  await mockApi(context, [openSession]);
  await open.goto("/");
  await open.getByRole("button", { name: "Application menu", exact: true }).click();
  await expect(open.getByRole("menuitem").first()).toBeVisible();
  await expect(open.getByRole("menuitem", { name: "Change password" })).toHaveCount(0);
  await expect(open.getByRole("menuitem", { name: "Log out everywhere" })).toHaveCount(0);
});

test("TC-029 (#277) the Change password dialog opens empty and Cancel, Escape and close send nothing", async ({ page, context }) => {
  const api = await mockAccountApi(context);
  await page.goto("/");
  const iconClose = page.getByRole("dialog", { name: "Change password" }).locator(".cds--modal-close");
  const cancel = page.getByRole("dialog", { name: "Change password" }).getByRole("button", { name: "Cancel", exact: true });
  for (const close of [() => cancel.click(), () => page.keyboard.press("Escape"), () => iconClose.click()]) {
    const dialog = await openChangePassword(page);
    await expect(page.getByRole("menuitem")).toHaveCount(0);
    for (const label of ["Current password", "New password", "Confirm new password"]) {
      await expect(dialog.getByLabel(label, { exact: true }), label).toHaveValue("");
    }
    await expect(passwordField(dialog, "New password")).toContainText("At least 12 characters");
    await expect(dialog.getByRole("button", { name: "Change password", exact: true })).toBeVisible();
    await expect(dialog.getByLabel("Current password", { exact: true })).toBeFocused();
    await dialog.getByLabel("Current password", { exact: true }).fill("typed but abandoned");
    await close();
    await expect(dialog).toBeHidden();
  }
  expect(count(api.recorded, "POST /api/v1/auth/password")).toBe(0);
});

test("TC-030 (#277) a valid change shows progress once, then the success notification", async ({ page, context }) => {
  const api = await mockAccountApi(context);
  api.replies["POST /api/v1/auth/password"] = ["hold"];
  await page.goto("/");
  const dialog = await openChangePassword(page);
  await fillPasswords(dialog, "old-password-123", "new-password-456");
  await dialog.getByRole("button", { name: "Change password", exact: true }).dblclick();
  const progress = dialog.getByRole("button", { name: "Changing password…", exact: true });
  await expect(progress).toBeDisabled();
  for (const label of ["Current password", "New password", "Confirm new password"]) {
    await expect(dialog.getByLabel(label, { exact: true }), label).toBeDisabled();
  }
  await expect.poll(() => api.held.length).toBe(1);
  expect(count(api.recorded, "POST /api/v1/auth/password")).toBe(1);
  expect(api.held[0].request().postDataJSON()).toEqual({ currentPassword: "old-password-123", newPassword: "new-password-456", newPasswordConfirmation: "new-password-456" });
  await api.held[0].fulfill({ status: 204 });
  await expect(dialog).toBeHidden();
  await expect(page.getByText("Password changed. Your other sessions have ended.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Application menu", exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Log in to Price follower" })).toHaveCount(0);
  expect(count(api.recorded, "POST /api/v1/auth/password")).toBe(1);
});

test("TC-031 (#277) each new-password rule message is shown on its field", async ({ page, context }) => {
  const api = await mockAccountApi(context);
  const cases = [
    { next: "elevenchars", confirmation: "elevenchars", field: "New password", reply: apiError(400, "PASSWORD_TOO_SHORT", "The password must have at least 12 characters.") },
    { next: "x".repeat(257), confirmation: "x".repeat(257), field: "New password", reply: apiError(400, "PASSWORD_TOO_LONG", "The password must have at most 256 characters.") },
    { next: "old-password-123", confirmation: "old-password-123", field: "New password", reply: apiError(400, "PASSWORD_UNCHANGED", "The new password must be different from the current password.") },
    { next: "new-password-456", confirmation: "new-password-789", field: "Confirm new password", reply: apiError(400, "PASSWORD_MISMATCH", "The new passwords do not match.") },
  ];
  api.replies["POST /api/v1/auth/password"] = cases.map((entry) => entry.reply);
  await page.goto("/");
  const dialog = await openChangePassword(page);
  for (const entry of cases) {
    const message = (entry.reply.json as { error: { message: string } }).error.message;
    await fillPasswords(dialog, "old-password-123", entry.next, entry.confirmation);
    await dialog.getByRole("button", { name: "Change password", exact: true }).click();
    await expect(passwordField(dialog, entry.field), message).toContainText(message);
    await expect(dialog).toBeVisible();
  }
});

test("TC-032 (#277) wrong current password, lock and busy messages are shown on the current password", async ({ page, context }) => {
  const api = await mockAccountApi(context);
  const messages = [
    apiError(403, "CURRENT_PASSWORD_INCORRECT", "The current password is incorrect."),
    apiError(429, "LOGIN_LOCKED", "Too many failed attempts. Wait one minute and try again."),
    apiError(429, "LOGIN_BUSY", "Too many login attempts are being checked. Try again in a moment."),
  ];
  api.replies["POST /api/v1/auth/password"] = [...messages];
  await page.goto("/");
  const dialog = await openChangePassword(page);
  for (const reply of messages) {
    const message = reply.json.error.message;
    await fillPasswords(dialog, "wrong-password-1", "new-password-456");
    await dialog.getByRole("button", { name: "Change password", exact: true }).click();
    await expect(passwordField(dialog, "Current password"), message).toContainText(message);
  }
});

test("TC-033 (#277) a network failure keeps the dialog open, then an ended session shows the login screen", async ({ page, context }) => {
  const api = await mockAccountApi(context);
  api.replies["POST /api/v1/auth/password"] = ["network", apiError(401, "AUTH_REQUIRED", "Log in to continue.")];
  await page.goto("/");
  const dialog = await openChangePassword(page);
  await fillPasswords(dialog, "old-password-123", "new-password-456");
  await dialog.getByRole("button", { name: "Change password", exact: true }).click();
  await expect(dialog.getByText("Could not change password")).toBeVisible();
  await expect(dialog.getByText(unreachable)).toBeVisible();
  await expect(dialog).toBeVisible();
  api.user = null;
  await dialog.getByRole("button", { name: "Change password", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Log in to Price follower" })).toBeVisible();
});

test("TC-034 (#277) a temporary password shows only the Choose your password screen until it is changed", async ({ page, context }) => {
  const api = await mockAccountApi(context, { user: null, loginUser: { username: "alice", role: "user", mustChangePassword: true } });
  await page.goto("/");
  await page.getByLabel("Username").fill("alice");
  await page.getByLabel("Password", { exact: true }).fill(temporaryPassword);
  await page.getByRole("button", { name: "Log in", exact: true }).click();
  const heading = page.getByRole("heading", { name: "Choose your password" });
  const expectOnlyTheScreen = async (what: string) => {
    await expect(heading, what).toBeVisible();
    await expect(page.getByText("You logged in with a temporary password. Choose your own password to continue."), what).toBeVisible();
    for (const label of ["Current password", "New password", "Confirm new password"]) {
      await expect(page.getByLabel(label, { exact: true }), `${what}: ${label}`).toBeVisible();
    }
    await expect(page.getByRole("button", { name: "Change password", exact: true }), what).toBeVisible();
    await expect(page.getByRole("button", { name: "Log out", exact: true }), what).toBeVisible();
    await expect(page.getByRole("button", { name: "Application menu", exact: true }), what).toHaveCount(0);
  };
  await expectOnlyTheScreen("after login");
  await page.goto("/items/synthetic-item");
  await expectOnlyTheScreen("item-details address");
  await page.reload();
  await expectOnlyTheScreen("after a reload");
  expect(api.recorded.filter((entry) => entry.includes("/api/v1/items")), "no item request").toEqual([]);

  api.replies["POST /api/v1/auth/password"] = [apiError(400, "PASSWORD_UNCHANGED", "The new password must be different from the current password.")];
  await fillPasswords(page.locator("body"), temporaryPassword, temporaryPassword);
  await page.getByRole("button", { name: "Change password", exact: true }).click();
  await expect(passwordField(page.locator("body"), "New password")).toContainText("The new password must be different from the current password.");

  await fillPasswords(page.locator("body"), temporaryPassword, "new-password-456");
  await page.getByRole("button", { name: "Change password", exact: true }).click();
  await expect(page.getByRole("heading", { name: "No items tracked yet" })).toBeVisible();
  await expect(heading).toHaveCount(0);
});

test("TC-034 (#277) Log out on the Choose your password screen shows the login screen", async ({ page, context }) => {
  const api = await mockAccountApi(context, { user: { username: "alice", role: "user", mustChangePassword: true } });
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Choose your password" })).toBeVisible();
  await page.getByRole("button", { name: "Log out", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Log in to Price follower" })).toBeVisible();
  expect(count(api.recorded, "POST /api/v1/auth/logout")).toBe(1);
});

test("TC-035 (#277) Add user asks only the username and shows the temporary password once", async ({ page, context }) => {
  const api = await mockAccountApi(context, { user: adminAccount });
  await page.goto("/");
  await page.getByRole("button", { name: "Add user" }).click();
  const dialog = page.getByRole("dialog", { name: "Add user" });
  await expect(dialog.getByRole("textbox", { name: "Username" })).toBeVisible();
  await expect(dialog.locator("input")).toHaveCount(1);
  await dialog.getByRole("textbox", { name: "Username" }).fill("alice");
  await dialog.getByRole("button", { name: "Add user", exact: true }).click();
  const added = page.getByRole("dialog", { name: "User added" });
  await expect(added).toContainText("Username");
  await expect(added).toContainText("alice");
  await expect(added).toContainText("Temporary password");
  await expect(added.getByText(temporaryPassword)).toBeVisible();
  await expect(added.getByRole("button", { name: /copy/i })).toBeVisible();
  await expect(added).toContainText("Give this temporary password to alice. It is shown only once; alice must choose a new password at the first login.");
  expect(api.recorded).toContain("POST /api/v1/admin/users");
  await added.getByRole("button", { name: "Done", exact: true }).click();
  await expect(added).toBeHidden();
  await expect(userRow(page, "alice")).toBeVisible();
  await expect(page.getByText(temporaryPassword)).toHaveCount(0);
});

test("TC-035 (#277) invalid and duplicate usernames keep their messages", async ({ page, context }) => {
  const api = await mockAccountApi(context, { user: adminAccount });
  api.replies["POST /api/v1/admin/users"] = [
    apiError(400, "INVALID_USERNAME", "Use 3 to 32 letters, digits, dots, dashes or underscores."),
    apiError(409, "USERNAME_TAKEN", "This username is already used."),
  ];
  await page.goto("/");
  await page.getByRole("button", { name: "Add user" }).click();
  const dialog = page.getByRole("dialog", { name: "Add user" });
  await expect(dialog.locator('input[type="password"]')).toHaveCount(0);
  for (const [name, message] of [["al", "Use 3 to 32 letters, digits, dots, dashes or underscores."], ["alice", "This username is already used."]]) {
    await dialog.getByRole("textbox", { name: "Username" }).fill(name);
    await dialog.getByRole("button", { name: "Add user", exact: true }).click();
    await expect(dialog.getByText(message)).toBeVisible();
  }
  await expect(page.getByRole("dialog", { name: "User added" })).toHaveCount(0);
});

test("TC-036 (#277) Reset password asks for confirmation and shows the new temporary password once", async ({ page, context }) => {
  const api = await mockAccountApi(context, { user: adminAccount, users: [{ ...aliceRow, mustChangePassword: false }] });
  api.replies["POST reset-password"] = ["hold"];
  await page.goto("/");
  const confirmation = page.getByRole("dialog", { name: "Reset password" });
  await userRow(page, "alice").getByRole("button", { name: "Reset password", exact: true }).click();
  await expect(confirmation).toContainText("Reset the password of alice? Their current password stops working, all their sessions end, and they must choose a new password at their next login.");
  await confirmation.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(confirmation).toBeHidden();
  expect(api.recorded.filter((entry) => entry.includes("reset-password"))).toEqual([]);

  await userRow(page, "alice").getByRole("button", { name: "Reset password", exact: true }).click();
  await confirmation.getByRole("button", { name: "Reset password", exact: true }).dblclick();
  await expect(confirmation.getByRole("button", { name: "Resetting…", exact: true })).toBeDisabled();
  await expect.poll(() => api.held.length).toBe(1);
  await api.held[0].fulfill({ json: { user: { ...aliceRow, mustChangePassword: true }, temporaryPassword: resetTemporaryPassword } });
  const shown = page.getByRole("dialog", { name: "Password reset" });
  await expect(shown.getByText(resetTemporaryPassword)).toBeVisible();
  await expect(shown).toContainText("Give this temporary password to alice. It is shown only once; alice must choose a new password at the next login.");
  expect(api.recorded.filter((entry) => entry.includes("reset-password"))).toHaveLength(1);
  await shown.getByRole("button", { name: "Done", exact: true }).click();
  await expect(shown).toBeHidden();
  await expect(page.getByText(resetTemporaryPassword)).toHaveCount(0);
});

test("TC-036 (#277) a failed reset keeps the confirmation open; a missing user reloads the list", async ({ page, context }) => {
  const api = await mockAccountApi(context, { user: adminAccount, users: [{ ...aliceRow }] });
  api.replies["POST reset-password"] = ["network"];
  await page.goto("/");
  const confirmation = page.getByRole("dialog", { name: "Reset password" });
  await userRow(page, "alice").getByRole("button", { name: "Reset password", exact: true }).click();
  await confirmation.getByRole("button", { name: "Reset password", exact: true }).click();
  await expect(confirmation.getByText(unreachable)).toBeVisible();
  await expect(confirmation).toBeVisible();
  await expect(page.getByRole("dialog", { name: "Password reset" })).toHaveCount(0);

  api.users.splice(0);
  const listsBefore = count(api.recorded, "GET /api/v1/admin/users");
  await confirmation.getByRole("button", { name: "Reset password", exact: true }).click();
  await expect(confirmation.getByText("This user no longer exists.")).toBeVisible();
  await expect.poll(() => count(api.recorded, "GET /api/v1/admin/users")).toBeGreaterThan(listsBefore);
  await expect(userRow(page, "alice")).toHaveCount(0);
});

test("TC-037 (#277) the user list shows Username, Last login and Temporary password with three row actions", async ({ page, context }) => {
  const api = await mockAccountApi(context, { user: adminAccount, users: [{ ...aliceRow }, { ...bobRow }] });
  await page.goto("/");
  const table = page.getByRole("table", { name: "Users" });
  await expect(userRow(page, "alice")).toBeVisible();
  await expect(table.getByRole("columnheader")).toHaveText(["Username", "Last login", "Temporary password"]);
  await expect(userRow(page, "alice").locator('td[data-label="Temporary password"]')).toHaveText("Yes");
  await expect(userRow(page, "bob").locator('td[data-label="Temporary password"]')).toHaveText("No");
  for (const username of ["alice", "bob"]) {
    await expect(userRow(page, username).getByRole("button"), username).toHaveText(["Reset password", "End sessions", "Remove"]);
  }
  api.users[0] = { ...aliceRow, mustChangePassword: false };
  await page.reload();
  await expect(userRow(page, "alice").locator('td[data-label="Temporary password"]')).toHaveText("No");
});

test("TC-038 (#277) End sessions needs no confirmation and reports the result", async ({ page, context }) => {
  const api = await mockAccountApi(context, { user: adminAccount, users: [{ ...aliceRow }] });
  api.replies["POST end-sessions"] = [{ status: 204 }, apiError(500, "INTERNAL_ERROR", "The server could not complete the request.")];
  await page.goto("/");
  await userRow(page, "alice").getByRole("button", { name: "End sessions", exact: true }).click();
  await expect(page.getByText("All sessions of alice have ended.")).toBeVisible();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  expect(count(api.recorded, "POST /api/v1/admin/users/alice/end-sessions")).toBe(1);
  await userRow(page, "alice").getByRole("button", { name: "End sessions", exact: true }).click();
  await expect(page.getByText("Could not end sessions")).toBeVisible();
  await expect(page.getByText("The server could not complete the request.")).toBeVisible();
});

test("TC-039 (#277) Log out everywhere sends the request without confirmation and shows the login screen", async ({ page, context }) => {
  const api = await mockAccountApi(context);
  await page.goto("/");
  await page.getByRole("button", { name: "Application menu", exact: true }).click();
  await page.getByRole("menuitem", { name: "Log out everywhere", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Log in to Price follower" })).toBeVisible();
  expect(count(api.recorded, "POST /api/v1/auth/logout-all")).toBe(1);
  expect(count(api.recorded, "POST /api/v1/auth/logout")).toBe(0);
});

test("TC-040 (#277) Remove asks for confirmation, removes the row and keeps the dialog on failure", async ({ page, context }) => {
  const api = await mockAccountApi(context, { user: adminAccount, users: [{ ...aliceRow }, { ...bobRow }] });
  api.replies.DELETE = ["network"];
  await page.goto("/");
  const dialog = page.getByRole("dialog", { name: "Remove user" });
  await userRow(page, "bob").getByRole("button", { name: "Remove", exact: true }).click();
  await expect(dialog).toContainText("Remove bob? They can no longer log in, and their items with their price history and AI reviews, their Claude token and their LeBoncoin session are deleted. This cannot be undone.");
  await dialog.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(dialog).toBeHidden();
  expect(api.recorded.filter((entry) => entry.startsWith("DELETE"))).toEqual([]);

  await userRow(page, "bob").getByRole("button", { name: "Remove", exact: true }).click();
  const remove = dialog.getByRole("button", { name: "Remove", exact: true });
  await expect(remove).toHaveClass(/cds--btn--danger/);
  await remove.click();
  await expect(dialog.getByText(unreachable)).toBeVisible();
  await expect(dialog).toBeVisible();
  await expect(userRow(page, "bob")).toBeVisible();

  await remove.click();
  await expect(dialog).toBeHidden();
  await expect(page.getByText("bob was removed.")).toBeVisible();
  await expect(userRow(page, "bob")).toHaveCount(0);
  await expect(userRow(page, "alice")).toBeVisible();
});

test("TC-041 (#277) removing the last user shows the refusal and keeps the user; admin is never listed", async ({ page, context }) => {
  const api = await mockAccountApi(context, { user: adminAccount, users: [{ ...aliceRow }] });
  api.replies.DELETE = [apiError(409, "LAST_USER", "alice is the last user and cannot be removed. Add another user first.")];
  await page.goto("/");
  await userRow(page, "alice").getByRole("button", { name: "Remove", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Remove user" });
  await dialog.getByRole("button", { name: "Remove", exact: true }).click();
  await expect(page.getByText("alice is the last user and cannot be removed. Add another user first.")).toBeVisible();
  await expect(userRow(page, "alice")).toBeVisible();
  await expect(userRow(page, "admin")).toHaveCount(0);
});

test("TC-044 (#277) Information, Settings and Log out keep working next to the new entries", async ({ page, context }) => {
  const api = await mockAccountApi(context);
  await page.goto("/");
  await page.getByRole("button", { name: "Application menu", exact: true }).click();
  await expect(page.getByRole("menuitem")).toHaveText(userMenuEntries);
  await page.getByRole("menuitem", { name: "Information", exact: true }).click();
  const information = page.getByRole("dialog", { name: "Information" });
  await expect(information).toContainText(version);
  await page.keyboard.press("Escape");
  await expect(information).toBeHidden();
  await page.getByRole("button", { name: "Application menu", exact: true }).click();
  await page.getByRole("menuitem", { name: "Settings", exact: true }).click();
  const settings = page.getByRole("dialog", { name: "Settings" });
  await expect(settings).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(settings).toBeHidden();
  await page.getByRole("button", { name: "Application menu", exact: true }).click();
  await page.getByRole("menuitem", { name: "Log out", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Log in to Price follower" })).toBeVisible();
  expect(count(api.recorded, "POST /api/v1/auth/logout")).toBe(1);
  expect(count(api.recorded, "POST /api/v1/auth/logout-all")).toBe(0);
});

test("TC-042 (#277) an ended session shows the login screen on opening an item and on refresh", async ({ page, context }) => {
  const api = await mockAccountApi(context);
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "No items tracked yet" })).toBeVisible();
  await page.getByRole("button", { name: "Application menu", exact: true }).click();
  await expect(page.getByRole("menuitem")).toHaveText(userMenuEntries);
  await page.keyboard.press("Escape");
  api.itemsStatus = 401;
  await page.goto("/items/synthetic-item");
  await expect(page.getByRole("heading", { name: "Log in to Price follower" })).toBeVisible();

  api.user = { username: "alice", role: "user", mustChangePassword: false };
  api.itemsStatus = 200;
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "No items tracked yet" })).toBeVisible();
  api.itemsStatus = 401;
  await page.reload();
  await expect(page.getByRole("heading", { name: "Log in to Price follower" })).toBeVisible();
});
