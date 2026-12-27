import { expect, test, type BrowserContext, type Locator, type Page, type Route } from "@playwright/test";
import { withGoal } from "../src/purchaseGoalChoice";
import { isGoalWithinLimit } from "../src/purchaseGoalLimit";

const timestamp = "2026-10-04T08:00:00Z";
const baseItem = {
  id: "lbc-1", title: "LeBoncoin laptop", platform: "leboncoin", listingId: "1234567890", asin: null,
  marketplace: "leboncoin.fr", url: "https://www.leboncoin.fr/ad/ordinateurs/1234567890", thumbnailUrl: null,
  status: "active", latestPrice: { amountCents: 15000, currency: "EUR", timestamp },
  lastThreeDetections: [{ amountCents: 15000, currency: "EUR", timestamp }], secondHandOffer: null,
  lastAttempt: null, nextCheckAt: null, addedAt: timestamp, purchaseGoal: "",
};
const idleReview = { tokenConfigured: true, running: false, lastAttempt: null, latest: null, history: [] };

async function mockApi(context: BrowserContext, options: { goal?: string; failSave?: boolean } = {}) {
  const state = { goal: options.goal ?? "", running: false, puts: [] as string[], posts: [] as unknown[] };
  await context.route("**/*", async (route) => {
    const url = new URL(route.request().url());
    if (url.origin !== "http://127.0.0.1:4173") return route.abort();
    if (!url.pathname.startsWith("/api/")) return route.continue();
    if (url.pathname === "/api/v1/auth/session") return route.fulfill({ json: { mode: "open", user: null } });
    const method = route.request().method();
    const item = () => ({ ...baseItem, purchaseGoal: state.goal });
    if (method === "GET" && url.pathname === "/api/v1/items") return route.fulfill({ json: { items: [] } });
    if (method === "POST" && url.pathname === "/api/v1/items") {
      const body = route.request().postDataJSON();
      state.posts.push(body);
      state.goal = body.purchaseGoal.trim();
      return route.fulfill({ status: 201, json: item() });
    }
    if (method === "GET" && url.pathname === `/api/v1/items/${baseItem.id}`) {
      return route.fulfill({ json: { ...item(), aiReview: { ...idleReview, running: state.running } } });
    }
    if (method === "PUT" && url.pathname === `/api/v1/items/${baseItem.id}/purchase-goal`) {
      const goal = route.request().postDataJSON().purchaseGoal;
      state.puts.push(goal);
      if (options.failSave) {
        return route.fulfill({ status: 500, json: { error: { code: "INTERNAL_ERROR", message: "The server could not complete the request." } } });
      }
      state.goal = goal.trim();
      state.running = true;
      return route.fulfill({ json: { purchaseGoal: state.goal, changed: true, reviewStarted: true } });
    }
    return route.abort();
  });
  return state;
}

test("add form sends the purchase goal and the details page shows it", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  await page.getByRole("button", { name: "Add item", exact: true }).first().click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("textbox", { name: "Listing URL" }).fill(baseItem.url);
  await dialog.getByRole("textbox", { name: "Purchase goal (optional)" }).fill("Install a light Linux distro");
  await dialog.getByRole("button", { name: "Add item", exact: true }).click();
  await expect(dialog).toBeHidden();
  expect(api.posts).toEqual([{ url: baseItem.url, purchaseGoal: "Install a light Linux distro" }]);
  await page.goto(`/items/${baseItem.id}`);
  await expect(page.getByRole("textbox", { name: "Purchase goal" })).toHaveValue("Install a light Linux distro");
});

test("saving a changed goal shows success and a pending review; clearing sends an empty goal", async ({ page, context }) => {
  const api = await mockApi(context, { goal: "Goal A" });
  await page.goto(`/items/${baseItem.id}`);
  const field = page.getByRole("textbox", { name: "Purchase goal" });
  const save = page.getByRole("button", { name: "Save goal" });
  await expect(field).toHaveValue("Goal A");
  await expect(save).toBeDisabled();
  await field.fill("Goal B");
  await save.click();
  await expect(page.getByText("Purchase goal saved. A new AI review was requested.")).toBeVisible();
  await expect(page.getByText("AI review in progress…")).toBeVisible();
  api.running = false;
  await field.fill("");
  await save.click();
  await expect(field).toHaveValue("");
  expect(api.puts).toEqual(["Goal B", ""]);
  await page.reload();
  await expect(page.getByRole("textbox", { name: "Purchase goal" })).toHaveValue("");
});

test("failed save shows an error and keeps the text; keyboard save works", async ({ page, context }) => {
  const api = await mockApi(context, { failSave: true });
  await page.goto(`/items/${baseItem.id}`);
  const field = page.getByRole("textbox", { name: "Purchase goal" });
  await field.fill("Long goal\nwith several paragraphs");
  await page.keyboard.press("Tab");
  await expect(page.getByRole("button", { name: "Save goal" })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByText("Could not save purchase goal")).toBeVisible();
  await expect(field).toHaveValue("Long goal\nwith several paragraphs");
  expect(api.puts).toEqual(["Long goal\nwith several paragraphs"]);
});

// Issue #304: choose an existing purchase goal (TC-006 to TC-014).

type GoalsReply = "ok" | "hold" | "fail" | "abort";
type MockItem = { id: string; platform: "leboncoin" | "amazon"; goal: string };

const lbcUrl = baseItem.url;
const otherLbcUrl = "https://www.leboncoin.fr/ad/ordinateurs/2222222222";
const amazonUrl = "https://www.amazon.fr/dp/B012345678";

// The server order: letter case ignored, then the exact text.
function byGoal(a: string, b: string) {
  const x = a.toLowerCase();
  const y = b.toLowerCase();
  if (x !== y) return x < y ? -1 : 1;
  return a < b ? -1 : a > b ? 1 : 0;
}

const goalLimitMessage = "The purchase goal must have at most 3 lines and 300 characters.";
const goalRefusal = { error: { code: "INVALID_PURCHASE_GOAL", message: goalLimitMessage } };

// Held goal requests must be answered or aborted before the test ends: removing the routes
// would resume them to the dev server proxy, whose backend is not running.
const heldGoalRoutes: Route[] = [];
test.afterEach(async () => {
  await Promise.all(heldGoalRoutes.splice(0).map((route) => route.abort().catch(() => {})));
});

// mockGoalsApi serves the goals list as the server derives it: the goals of other items
// (otherGoals) plus the current goals of the mocked items, merged and ordered.
async function mockGoalsApi(context: BrowserContext, options: {
  otherGoals?: string[];
  items?: MockItem[];
  goalsReply?: GoalsReply;
  failSave?: boolean;
  postStatus?: number;
  // staleGoals is served as is, instead of the goals derived from the items (issue #412).
  staleGoals?: string[];
  // rejectGoal answers add and save with the goal limit refusal (issue #412).
  rejectGoal?: boolean;
} = {}) {
  const state = {
    items: [...(options.items ?? [])],
    goalsReply: options.goalsReply ?? ("ok" as GoalsReply),
    goalRequests: 0,
    running: false,
    posts: [] as { url: string; purchaseGoal: string }[],
    puts: [] as { id: string; purchaseGoal: string }[],
    goals() {
      if (options.staleGoals) return [...options.staleGoals];
      const all = [...(options.otherGoals ?? []), ...state.items.map((item) => item.goal)];
      return [...new Set(all.filter((goal) => goal.trim() !== ""))].sort(byGoal);
    },
    async releaseGoals() {
      state.goalsReply = "ok";
      await Promise.all(heldGoalRoutes.splice(0).map((route) => route.fulfill({ json: { purchaseGoals: state.goals() } })));
    },
  };
  const json = (item: MockItem) => ({
    ...baseItem, id: item.id, platform: item.platform, purchaseGoal: item.goal,
    title: item.platform === "amazon" ? "Amazon lamp" : baseItem.title,
  });
  await context.route("**/*", async (route) => {
    const url = new URL(route.request().url());
    if (url.origin !== "http://127.0.0.1:4173") return route.abort();
    if (!url.pathname.startsWith("/api/")) return route.continue();
    if (url.pathname === "/api/v1/auth/session") return route.fulfill({ json: { mode: "open", user: null } });
    const method = route.request().method();
    if (method === "GET" && url.pathname === "/api/v1/purchase-goals") {
      state.goalRequests++;
      if (state.goalsReply === "hold") {
        heldGoalRoutes.push(route);
        return;
      }
      if (state.goalsReply === "abort") return route.abort();
      if (state.goalsReply === "fail") {
        return route.fulfill({ status: 500, json: { error: { code: "INTERNAL_ERROR", message: "The server could not complete the request." } } });
      }
      return route.fulfill({ json: { purchaseGoals: state.goals() } });
    }
    if (method === "GET" && url.pathname === "/api/v1/items") return route.fulfill({ json: { items: state.items.map(json) } });
    if (method === "POST" && url.pathname === "/api/v1/items") {
      const body = route.request().postDataJSON();
      state.posts.push(body);
      if (options.rejectGoal) return route.fulfill({ status: 400, json: goalRefusal });
      if (options.postStatus) {
        return route.fulfill({ status: options.postStatus, json: { error: { code: "ITEM_ALREADY_TRACKED", message: "This listing is already being tracked." } } });
      }
      const platform = body.url.includes("amazon.") ? "amazon" : "leboncoin";
      const item: MockItem = { id: `added-${state.posts.length}`, platform, goal: body.purchaseGoal.trim() };
      state.items.push(item);
      return route.fulfill({ status: 201, json: json(item) });
    }
    const item = state.items.find((candidate) => url.pathname.startsWith(`/api/v1/items/${candidate.id}`));
    if (item && method === "GET" && url.pathname === `/api/v1/items/${item.id}`) {
      return route.fulfill({ json: { ...json(item), aiReview: item.platform === "amazon" ? null : { ...idleReview, running: state.running } } });
    }
    if (item && method === "PUT" && url.pathname === `/api/v1/items/${item.id}/purchase-goal`) {
      const goal = route.request().postDataJSON().purchaseGoal;
      state.puts.push({ id: item.id, purchaseGoal: goal });
      if (options.rejectGoal) return route.fulfill({ status: 400, json: goalRefusal });
      if (options.failSave) {
        return route.fulfill({ status: 500, json: { error: { code: "INTERNAL_ERROR", message: "The server could not complete the request." } } });
      }
      const changed = goal.trim() !== item.goal;
      item.goal = goal.trim();
      state.running = changed;
      return route.fulfill({ json: { purchaseGoal: item.goal, changed, reviewStarted: changed } });
    }
    return route.abort();
  });
  return state;
}

const itemA = (goal: string): MockItem => ({ id: baseItem.id, platform: "leboncoin", goal });

async function openAddForm(page: Page, url = lbcUrl) {
  await page.getByRole("button", { name: "Add item", exact: true }).first().click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("textbox", { name: "Listing URL" }).fill(url);
  return dialog;
}

async function submitAddForm(dialog: Locator) {
  await dialog.getByRole("button", { name: "Add item", exact: true }).click();
  await expect(dialog).toBeHidden();
}

const addChoice = (scope: Page | Locator) => scope.getByRole("combobox", { name: "Purchase goal (optional)", exact: true });
const detailChoice = (page: Page) => page.getByRole("combobox", { name: "Purchase goal", exact: true });
const goalText = (scope: Page | Locator) => scope.getByRole("textbox", { name: "Goal text", exact: true });
const saveGoal = (page: Page) => page.getByRole("button", { name: "Save goal" });
// The value shown by the Carbon drop-down, without the title of its menu icon.
const selectedValue = (combobox: Locator) => combobox.locator(".cds--list-box__label");

async function choose(page: Page, combobox: Locator, label: string, index = 0) {
  await combobox.click();
  await page.getByRole("option", { name: label, exact: true }).nth(index).click();
  await expect(page.getByRole("option")).toHaveCount(0);
  // Issue #459: wait until the selection is applied before the caller types.
  await expect(selectedValue(combobox)).toHaveText(label);
}

// pickAndType (issue #459) opens the drop-down, then clicks the option and types text in the
// existing "Goal text" field in the same browser task, so the typing lands before any late
// selection callback of the drop-down. The field must already be shown.
async function pickAndType(page: Page, combobox: Locator, label: string, text: string) {
  await combobox.click();
  const option = page.getByRole("option", { name: label, exact: true }).first();
  await expect(option).toBeVisible();
  const typed = await option.evaluate((element, value) => {
    const field = [...document.querySelectorAll("textarea")].find((candidate) =>
      [...(candidate.labels ?? [])].some((labelElement) => labelElement.textContent?.trim() === "Goal text"));
    if (!field) return false;
    (element as HTMLElement).click();
    const setValue = Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, "value")!.set!;
    setValue.call(field, value);
    field.dispatchEvent(new Event("input", { bubbles: true }));
    return true;
  }, text);
  expect(typed).toBe(true);
}

async function expectOptions(page: Page, combobox: Locator, labels: string[]) {
  await combobox.click();
  await expect(page.getByRole("option")).toHaveText(labels);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("option")).toHaveCount(0);
}

// highlightWithArrows opens the focused drop-down with ArrowDown and moves to the option.
async function highlightWithArrows(page: Page, combobox: Locator, label: string) {
  await page.keyboard.press("ArrowDown");
  const option = page.getByRole("option", { name: label, exact: true }).first();
  await expect(option).toBeVisible();
  const id = (await option.getAttribute("id")) ?? "";
  for (let step = 0; step < 10 && (await combobox.getAttribute("aria-activedescendant")) !== id; step++) {
    await page.keyboard.press("ArrowDown");
  }
  await expect(combobox).toHaveAttribute("aria-activedescendant", id);
}

async function tabTo(page: Page, target: Locator) {
  for (let step = 0; step < 6 && !(await target.evaluate((element) => element === document.activeElement)); step++) {
    await page.keyboard.press("Tab");
  }
  await expect(target).toBeFocused();
}

// expectOneLine checks that the visible text of element is laid out on a single line.
async function expectOneLine(element: Locator, what: string) {
  const spread = await element.evaluate((root) => {
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    const tops: number[] = [];
    for (let node = walker.nextNode(); node; node = walker.nextNode()) {
      if (node.parentElement?.closest("svg")) continue;
      const range = document.createRange();
      range.selectNodeContents(node);
      for (const rect of range.getClientRects()) if (rect.width > 0) tops.push(rect.top);
    }
    return tops.length ? Math.max(...tops) - Math.min(...tops) : 0;
  });
  expect(spread, `${what} wraps`).toBeLessThan(4);
}

async function expectFitsNarrowScreen(page: Page, combobox: Locator, field: Locator) {
  const width = page.viewportSize()!.width;
  const inside = async (locator: Locator, what: string) => {
    const box = await locator.boundingBox();
    expect(box, what).not.toBeNull();
    expect(box!.x, `${what} left`).toBeGreaterThanOrEqual(-0.5);
    expect(box!.x + box!.width, `${what} right`).toBeLessThanOrEqual(width + 0.5);
  };
  await inside(combobox, "drop-down");
  await inside(field, "goal text");
  await expectOneLine(selectedValue(combobox), "selected value");
  await combobox.click();
  const options = page.getByRole("option");
  await expect(options.first()).toBeVisible();
  for (const [index, option] of (await options.all()).entries()) {
    await inside(option, `option ${index}`);
    await expectOneLine(option, `option ${index}`);
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
  await page.keyboard.press("Escape");
}

test.describe("issue #304 add form", () => {
  test("TC-006 choosing an existing goal in the add form, in order and with four-word labels", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["browsing", "Gaming", "gaming", "install a light Linux distro for my parents", "photo editing"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    const choice = addChoice(dialog);
    await expect(choice).toBeVisible();
    await expect(dialog.getByText("Purchase goal (optional)", { exact: true })).toBeVisible();
    await expect(selectedValue(choice)).toHaveText("No goal");
    await expect(goalText(dialog)).toHaveCount(0);
    await expect(dialog.getByRole("textbox", { name: "Purchase goal (optional)" })).toHaveCount(0);
    await expectOptions(page, choice, ["No goal", "browsing", "Gaming", "gaming", "install a light Linux…", "photo editing", "New goal"]);
    await choose(page, choice, "install a light Linux…");
    await expect(selectedValue(choice)).toHaveText("install a light Linux…");
    await expect(goalText(dialog)).toHaveValue("install a light Linux distro for my parents");
    await expect(goalText(dialog)).toBeEditable();
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "install a light Linux distro for my parents" }]);
    await page.goto(`/items/${api.items[0].id}`);
    await expect(selectedValue(detailChoice(page))).toHaveText("install a light Linux…");
    await expect(goalText(page)).toHaveValue("install a light Linux distro for my parents");
  });

  test("TC-006 labels: four words in full, five words shortened, one word as is", async ({ page, context }) => {
    await mockGoalsApi(context, { otherGoals: ["Gaming", "set up a home server", "set up a server"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await expectOptions(page, addChoice(dialog), ["No goal", "Gaming", "set up a home…", "set up a server", "New goal"]);
    await choose(page, addChoice(dialog), "set up a server");
    await expect(selectedValue(addChoice(dialog))).toHaveText("set up a server");
    await choose(page, addChoice(dialog), "set up a home…");
    await expect(selectedValue(addChoice(dialog))).toHaveText("set up a home…");
    await expect(goalText(dialog)).toHaveValue("set up a home server");
    await choose(page, addChoice(dialog), "Gaming");
    await expect(selectedValue(addChoice(dialog))).toHaveText("Gaming");
  });

  test("TC-006 goals with the same first four words stay separate options", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["install a light Linux distro", "install a light Linux laptop"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await expectOptions(page, addChoice(dialog), ["No goal", "install a light Linux…", "install a light Linux…", "New goal"]);
    await choose(page, addChoice(dialog), "install a light Linux…", 1);
    await expect(goalText(dialog)).toHaveValue("install a light Linux laptop");
    await choose(page, addChoice(dialog), "install a light Linux…", 0);
    await expect(goalText(dialog)).toHaveValue("install a light Linux distro");
    await choose(page, addChoice(dialog), "install a light Linux…", 1);
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "install a light Linux laptop" }]);
  });

  test("TC-006 a goal with tabs and line breaks is shown on one line", async ({ page, context }) => {
    await mockGoalsApi(context, { otherGoals: ["install\ta\nlight Linux distro"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await expectOptions(page, addChoice(dialog), ["No goal", "install a light Linux…", "New goal"]);
    await choose(page, addChoice(dialog), "install a light Linux…");
    await expect(selectedValue(addChoice(dialog))).toHaveText("install a light Linux…");
    await expectOneLine(selectedValue(addChoice(dialog)), "selected value");
    await expect(goalText(dialog)).toHaveValue("install\ta\nlight Linux distro");
  });

  test("TC-006 keeping No goal adds the item without a goal", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await expect(selectedValue(addChoice(dialog))).toHaveText("No goal");
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "" }]);
  });

  test("TC-007 New goal shows an empty field; the reopened form offers the new goal", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming", "install a light Linux distro"] });
    await page.goto("/");
    let dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "New goal");
    await expect(selectedValue(addChoice(dialog))).toHaveText("New goal");
    await expect(goalText(dialog)).toBeVisible();
    await expect(goalText(dialog)).toHaveValue("");
    await goalText(dialog).fill("photo editing");
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "photo editing" }]);
    const requests = api.goalRequests;
    dialog = await openAddForm(page, otherLbcUrl);
    await expect(selectedValue(addChoice(dialog))).toHaveText("No goal");
    expect(api.goalRequests).toBeGreaterThan(requests);
    await expect(goalText(dialog)).toHaveCount(0);
    await expectOptions(page, addChoice(dialog), ["No goal", "Gaming", "install a light Linux…", "photo editing", "New goal"]);
  });

  test("TC-007 a whitespace-only new goal adds the item without a goal", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming"] });
    await page.goto("/");
    let dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "New goal");
    await goalText(dialog).fill("   ");
    await submitAddForm(dialog);
    expect(api.posts).toHaveLength(1);
    expect(api.posts[0].purchaseGoal.trim()).toBe("");
    expect(api.items[0].goal).toBe("");
    dialog = await openAddForm(page, otherLbcUrl);
    await expectOptions(page, addChoice(dialog), ["No goal", "Gaming", "New goal"]);
  });

  for (const [typed, reopened] of [
    ["Gaming", ["No goal", "Gaming", "install a light Linux…", "New goal"]],
    ["gaming", ["No goal", "Gaming", "gaming", "install a light Linux…", "New goal"]],
  ] as const) {
    test(`TC-007 new goal "${typed}" next to the existing goal "Gaming"`, async ({ page, context }) => {
      const api = await mockGoalsApi(context, { otherGoals: ["Gaming", "install a light Linux distro"] });
      await page.goto("/");
      let dialog = await openAddForm(page);
      await choose(page, addChoice(dialog), "New goal");
      await goalText(dialog).fill(typed);
      await submitAddForm(dialog);
      expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: typed }]);
      dialog = await openAddForm(page, otherLbcUrl);
      await expectOptions(page, addChoice(dialog), [...reopened]);
    });
  }

  test("TC-007 a failed add keeps the dialog, New goal and the typed text", async ({ page, context }) => {
    await mockGoalsApi(context, { otherGoals: ["Gaming"], postStatus: 409 });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "New goal");
    await goalText(dialog).fill("photo editing");
    await dialog.getByRole("button", { name: "Add item", exact: true }).click();
    await expect(dialog.getByText("This listing is already being tracked.").first()).toBeVisible();
    await expect(dialog).toBeVisible();
    await expect(selectedValue(addChoice(dialog))).toHaveText("New goal");
    await expect(goalText(dialog)).toHaveValue("photo editing");
  });

  test("TC-008 selecting an option replaces the text typed under New goal", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming", "install a light Linux distro for my parents"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "New goal");
    await goalText(dialog).fill("x");
    await choose(page, addChoice(dialog), "Gaming");
    await expect(goalText(dialog)).toHaveValue("Gaming");
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "Gaming" }]);
  });

  test("TC-008 a modified goal abandoned for No goal is not sent", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "Gaming");
    await goalText(dialog).fill("Gaming!");
    await choose(page, addChoice(dialog), "No goal");
    await expect(goalText(dialog)).toHaveCount(0);
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "" }]);
  });

  test("TC-008 New goal after a modified goal or abandoned text starts empty", async ({ page, context }) => {
    await mockGoalsApi(context, { otherGoals: ["Gaming"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "Gaming");
    await goalText(dialog).fill("Gaming!");
    await choose(page, addChoice(dialog), "New goal");
    await expect(goalText(dialog)).toHaveValue("");

    await page.goto("/");
    const fresh = await openAddForm(page);
    await choose(page, addChoice(fresh), "New goal");
    await goalText(fresh).fill("a");
    await choose(page, addChoice(fresh), "No goal");
    await choose(page, addChoice(fresh), "New goal");
    await expect(goalText(fresh)).toHaveValue("");
  });

  test("TC-008 an adapted existing goal is sent for the new item only", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming"], items: [{ id: "other", platform: "leboncoin", goal: "install a light Linux distro for my parents" }] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "install a light Linux…");
    await goalText(dialog).fill("install a light Linux distro for my sister");
    await expect(selectedValue(addChoice(dialog))).toHaveText("install a light Linux…");
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "install a light Linux distro for my sister" }]);
    expect(api.puts).toEqual([]);
    expect(api.items.find((item) => item.id === "other")?.goal).toBe("install a light Linux distro for my parents");
  });

  for (const cleared of ["", "   "]) {
    test(`TC-008 an existing goal whose text is cleared to "${cleared}" adds no goal`, async ({ page, context }) => {
      const api = await mockGoalsApi(context, { otherGoals: ["Gaming"] });
      await page.goto("/");
      const dialog = await openAddForm(page);
      await choose(page, addChoice(dialog), "Gaming");
      await goalText(dialog).fill(cleared);
      await submitAddForm(dialog);
      expect(api.posts).toHaveLength(1);
      expect(api.posts[0].purchaseGoal.trim()).toBe("");
    });
  }

  test("TC-008 selecting the same goal again restores its text", async ({ page, context }) => {
    await mockGoalsApi(context, { otherGoals: ["Gaming"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "Gaming");
    await goalText(dialog).fill("Gaming on weekends");
    await choose(page, addChoice(dialog), "Gaming");
    await expect(goalText(dialog)).toHaveValue("Gaming");
  });

  test("TC-009 without existing goals the add form keeps the free-text field", async ({ page, context }) => {
    const api = await mockGoalsApi(context);
    await page.goto("/");
    const dialog = await openAddForm(page);
    const field = dialog.getByRole("textbox", { name: "Purchase goal (optional)" });
    await expect(field).toBeVisible();
    await expect(field).toHaveValue("");
    expect(await field.evaluate((element) => element.tagName)).toBe("TEXTAREA");
    await expect(addChoice(dialog)).toHaveCount(0);
    await field.fill("Gaming");
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "Gaming" }]);
  });

  test("TC-009 nothing typed without existing goals sends no goal; the reopened form has no drop-down", async ({ page, context }) => {
    const api = await mockGoalsApi(context);
    await page.goto("/");
    let dialog = await openAddForm(page);
    await expect(dialog.getByRole("textbox", { name: "Purchase goal (optional)" })).toBeVisible();
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "" }]);
    dialog = await openAddForm(page, otherLbcUrl);
    await expect(dialog.getByRole("textbox", { name: "Purchase goal (optional)" })).toBeVisible();
    await expect(addChoice(dialog)).toHaveCount(0);
  });

  test("TC-010 while the goals load, the add form shows a loading indicator and adds without a goal", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming"], goalsReply: "hold" });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await expect(dialog.getByText("Loading your purchase goals…")).toBeVisible();
    await expect(addChoice(dialog)).toHaveCount(0);
    await expect(dialog.getByRole("button", { name: "Add item", exact: true })).toBeEnabled();
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "" }]);
  });

  for (const reply of ["fail", "abort"] as const) {
    test(`TC-010 goals not loadable (${reply}): the add form offers the free-text field`, async ({ page, context }) => {
      const api = await mockGoalsApi(context, { otherGoals: ["Gaming"], goalsReply: reply });
      await page.goto("/");
      const dialog = await openAddForm(page);
      const field = dialog.getByRole("textbox", { name: "Purchase goal (optional)" });
      await expect(field).toBeVisible();
      await expect(addChoice(dialog)).toHaveCount(0);
      await field.fill("Gaming");
      await submitAddForm(dialog);
      expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "Gaming" }]);
    });
  }

  test("TC-012 keyboard only: choose a goal, adapt it and add the item", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming", "install a light Linux distro for my parents"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    const choice = addChoice(dialog);
    await expect(choice).toBeVisible();
    await expect(dialog.getByText("Purchase goal (optional)", { exact: true })).toBeVisible();
    await dialog.getByRole("textbox", { name: "Listing URL" }).focus();
    await page.keyboard.press("Tab");
    await expect(choice).toBeFocused();
    await highlightWithArrows(page, choice, "Gaming");
    await page.keyboard.press("Enter");
    await expect(page.getByRole("option")).toHaveCount(0);
    await expect(selectedValue(choice)).toHaveText("Gaming");
    // The selected option is exposed to assistive technologies.
    await page.keyboard.press("ArrowDown");
    await expect(page.getByRole("option", { name: "Gaming", exact: true, selected: true })).toBeVisible();
    await expect(page.getByRole("option", { selected: true })).toHaveCount(1);
    // Escape closes the options without changing the selection.
    await page.keyboard.press("Escape");
    await expect(page.getByRole("option")).toHaveCount(0);
    await expect(selectedValue(choice)).toHaveText("Gaming");
    await expect(choice).toBeFocused();
    await page.keyboard.press("Tab");
    await expect(goalText(dialog)).toBeFocused();
    await expect(goalText(dialog)).toHaveValue("Gaming");
    await expect(dialog.getByText("Goal text", { exact: true })).toBeVisible();
    await page.keyboard.press("ControlOrMeta+End");
    await page.keyboard.type(" on Linux");
    await tabTo(page, dialog.getByRole("button", { name: "Add item", exact: true }));
    await page.keyboard.press("Enter");
    await expect(dialog).toBeHidden();
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "Gaming on Linux" }]);
  });

  test("TC-012 narrow screen: the add form goal choice fits 320 px", async ({ page, context }) => {
    await page.setViewportSize({ width: 320, height: 640 });
    await mockGoalsApi(context, { otherGoals: ["Gaming", "install a light Linux distro for my parents"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "install a light Linux…");
    await expectFitsNarrowScreen(page, addChoice(dialog), goalText(dialog));
  });

  test("TC-013 an Amazon URL offers the goal choice and saves the chosen goal", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming"] });
    await page.goto("/");
    const dialog = await openAddForm(page, amazonUrl);
    await choose(page, addChoice(dialog), "Gaming");
    await expect(goalText(dialog)).toHaveValue("Gaming");
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: amazonUrl, purchaseGoal: "Gaming" }]);
    await expect(page.getByText("Amazon lamp").first()).toBeVisible();
    await page.goto(`/items/${api.items[0].id}`);
    await expect(page.getByRole("heading", { name: "Amazon lamp" })).toBeVisible();
    await expect(selectedValue(detailChoice(page))).toHaveText("Gaming");
    await expect(goalText(page)).toHaveValue("Gaming");
    await expect(saveGoal(page)).toBeVisible();
  });

  test("TC-013 an Amazon URL with a new goal saves it and offers it next time", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming"] });
    await page.goto("/");
    const dialog = await openAddForm(page, amazonUrl);
    await choose(page, addChoice(dialog), "New goal");
    await goalText(dialog).fill("Brand new text");
    await submitAddForm(dialog);
    expect(api.posts).toHaveLength(1);
    expect(api.items[0]).toMatchObject({ platform: "amazon", goal: "Brand new text" });
    await expect(page.getByText("Amazon lamp").first()).toBeVisible();
    const next = await openAddForm(page, otherLbcUrl);
    await expectOptions(page, addChoice(next), ["No goal", "Brand new text", "Gaming", "New goal"]);
  });
});

test.describe("issue #304 details page", () => {
  test("TC-009 the first goal saved on a page without existing goals shows the drop-down", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("")] });
    await page.goto(`/items/${baseItem.id}`);
    const field = page.getByRole("textbox", { name: "Purchase goal" });
    await expect(field).toHaveValue("");
    await expect(saveGoal(page)).toBeDisabled();
    await expect(detailChoice(page)).toHaveCount(0);
    await field.fill("Gaming");
    await saveGoal(page).click();
    await expect(page.getByText("Purchase goal saved. A new AI review was requested.")).toBeVisible();
    await expect(selectedValue(detailChoice(page))).toHaveText("Gaming");
    await expect(goalText(page)).toHaveValue("Gaming");
    await expect(saveGoal(page)).toBeDisabled();
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "Gaming" }]);
  });

  test("TC-009 a failed first save keeps the text and shows no drop-down", async ({ page, context }) => {
    await mockGoalsApi(context, { items: [itemA("")], failSave: true });
    await page.goto(`/items/${baseItem.id}`);
    const field = page.getByRole("textbox", { name: "Purchase goal" });
    await field.fill("Gaming");
    await saveGoal(page).click();
    await expect(page.getByText("Could not save purchase goal")).toBeVisible();
    await expect(field).toHaveValue("Gaming");
    await expect(detailChoice(page)).toHaveCount(0);
  });

  test("TC-010 details page: a loading indicator, then the drop-down with the item's goal", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"], goalsReply: "hold" });
    await page.goto(`/items/${baseItem.id}`);
    await expect(page.getByText("Loading your purchase goals…").filter({ visible: true })).toBeVisible();
    await expect(saveGoal(page)).toHaveCount(0);
    await expect(detailChoice(page)).toHaveCount(0);
    await api.releaseGoals();
    await expect(selectedValue(detailChoice(page))).toHaveText("Gaming");
    await expect(goalText(page)).toHaveValue("Gaming");
  });

  test("TC-010 details page with goals not loadable keeps the free-text goal and saves it", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"], goalsReply: "fail" });
    await page.goto(`/items/${baseItem.id}`);
    const field = page.getByRole("textbox", { name: "Purchase goal" });
    await expect(field).toHaveValue("Gaming");
    await expect(detailChoice(page)).toHaveCount(0);
    await expect(saveGoal(page)).toBeDisabled();
    await field.fill("Office");
    await saveGoal(page).click();
    await expect(page.getByText("Purchase goal saved. A new AI review was requested.")).toBeVisible();
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "Office" }]);
  });

  test("TC-011 select another existing goal, save and reload", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await expect(selectedValue(detailChoice(page))).toHaveText("Gaming");
    await expect(goalText(page)).toHaveValue("Gaming");
    await expect(saveGoal(page)).toBeDisabled();
    await expectOptions(page, detailChoice(page), ["No goal", "Gaming", "Office", "New goal"]);
    await choose(page, detailChoice(page), "Office");
    await expect(goalText(page)).toHaveValue("Office");
    await expect(saveGoal(page)).toBeEnabled();
    await saveGoal(page).click();
    await expect(page.getByText("Purchase goal saved. A new AI review was requested.")).toBeVisible();
    await expect(page.getByText("AI review in progress…")).toBeVisible();
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "Office" }]);
    api.running = false;
    await page.reload();
    await expect(selectedValue(detailChoice(page))).toHaveText("Office");
    await expect(goalText(page)).toHaveValue("Office");
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "Office" }]);
  });

  test("TC-011 No goal hides the field and saving clears the goal", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await choose(page, detailChoice(page), "No goal");
    await expect(goalText(page)).toHaveCount(0);
    await expect(saveGoal(page)).toBeEnabled();
    await saveGoal(page).click();
    await expect(page.getByText(/^Purchase goal saved\./)).toBeVisible();
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "" }]);
    api.running = false;
    await page.reload();
    await expect(selectedValue(detailChoice(page))).toHaveText("No goal");
    await expect(goalText(page)).toHaveCount(0);
  });

  test("TC-011 a New goal typed and saved is offered and selected after reload", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await choose(page, detailChoice(page), "New goal");
    await expect(goalText(page)).toHaveValue("");
    await goalText(page).fill("photo editing");
    await saveGoal(page).click();
    await expect(page.getByText(/^Purchase goal saved\./)).toBeVisible();
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "photo editing" }]);
    api.running = false;
    await page.reload();
    await expect(selectedValue(detailChoice(page))).toHaveText("photo editing");
    await expectOptions(page, detailChoice(page), ["No goal", "Office", "photo editing", "New goal"]);
  });

  test("TC-011 New goal with no text clears the goal", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await choose(page, detailChoice(page), "New goal");
    await expect(saveGoal(page)).toBeEnabled();
    await saveGoal(page).click();
    await expect(page.getByText(/^Purchase goal saved\./)).toBeVisible();
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "" }]);
  });

  test("TC-011 modified goal text keeps the selection and is saved", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await goalText(page).fill("Gaming on Linux");
    await expect(selectedValue(detailChoice(page))).toHaveText("Gaming");
    await expect(saveGoal(page)).toBeEnabled();
    await saveGoal(page).click();
    await expect(page.getByText(/^Purchase goal saved\./)).toBeVisible();
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "Gaming on Linux" }]);
  });

  test("TC-011 back to the current goal disables Save goal", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await choose(page, detailChoice(page), "Office");
    await expect(saveGoal(page)).toBeEnabled();
    await choose(page, detailChoice(page), "Gaming");
    await expect(goalText(page)).toHaveValue("Gaming");
    await expect(saveGoal(page)).toBeDisabled();
    await goalText(page).fill("Gaming x");
    await expect(saveGoal(page)).toBeEnabled();
    await goalText(page).fill("Gaming");
    await expect(saveGoal(page)).toBeDisabled();
    await goalText(page).fill("Gaming ");
    await expect(saveGoal(page)).toBeDisabled();
    expect(api.puts).toEqual([]);
  });

  test("TC-011 an item without goal and existing goals: No goal selected, Save goal disabled", async ({ page, context }) => {
    await mockGoalsApi(context, { items: [itemA("")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await expect(selectedValue(detailChoice(page))).toHaveText("No goal");
    await expect(goalText(page)).toHaveCount(0);
    await expect(saveGoal(page)).toBeDisabled();
  });

  test("TC-011 a failed save keeps the selection and the text; the stored goal is unchanged", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"], failSave: true });
    await page.goto(`/items/${baseItem.id}`);
    await choose(page, detailChoice(page), "Office");
    await saveGoal(page).click();
    await expect(page.getByText("Could not save purchase goal")).toBeVisible();
    await expect(selectedValue(detailChoice(page))).toHaveText("Office");
    await expect(goalText(page)).toHaveValue("Office");
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "Office" }]);
    await page.reload();
    await expect(selectedValue(detailChoice(page))).toHaveText("Gaming");
  });

  test("TC-011 a long goal reads four words in the drop-down and in full in the field", async ({ page, context }) => {
    await mockGoalsApi(context, { items: [itemA("install a light Linux distro for my parents")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await expect(selectedValue(detailChoice(page))).toHaveText("install a light Linux…");
    await expect(goalText(page)).toHaveValue("install a light Linux distro for my parents");
  });

  test("TC-012 keyboard only on the details page: select a goal and save it", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["install a light Linux distro for my parents"] });
    await page.goto(`/items/${baseItem.id}`);
    const choice = detailChoice(page);
    await expect(selectedValue(choice)).toHaveText("Gaming");
    await expect(page.getByText("Purchase goal", { exact: true })).toBeVisible();
    await expect(page.getByText("Goal text", { exact: true })).toBeVisible();
    await choice.focus();
    await highlightWithArrows(page, choice, "install a light Linux…");
    await page.keyboard.press("Enter");
    await expect(selectedValue(choice)).toHaveText("install a light Linux…");
    await expect(goalText(page)).toHaveValue("install a light Linux distro for my parents");
    await tabTo(page, saveGoal(page));
    await page.keyboard.press("Enter");
    await expect(page.getByRole("status").filter({ hasText: "Purchase goal saved" })).toBeVisible();
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "install a light Linux distro for my parents" }]);
  });

  test("TC-012 narrow screen: the details goal choice fits 320 px", async ({ page, context }) => {
    await page.setViewportSize({ width: 320, height: 640 });
    await mockGoalsApi(context, { items: [itemA("install a light Linux distro for my parents")], otherGoals: ["Gaming"] });
    await page.goto(`/items/${baseItem.id}`);
    await expect(selectedValue(detailChoice(page))).toHaveText("install a light Linux…");
    await expectFitsNarrowScreen(page, detailChoice(page), goalText(page));
  });

  // Item sharing (FR-SHARE-004) is not in the API or the UI yet, so no shared item can be shown
  // (TS-GOAL-CHOICE-008). TC-001 proves that goals of other users' items are never offered.
  test.fixme("TC-014 a shared item's goal is read-only, without drop-down or Save goal", async () => {});
});

// Issue #412: purchase goal limit (TC-001 to TC-018) and goal choice clean-up (TC-019 to TC-026).

const freeTextHelper = "Sent to the AI review, e.g. what you will use the item for. At most 3 lines and 300 characters.";
const goalTextHelper = "Changes apply to this item only. At most 3 lines and 300 characters.";
// A goal saved before the limit: 500 characters on 5 lines.
const longLine = `${"word ".repeat(19)}word`;
const storedLongGoal = `${[longLine, longLine, longLine, longLine].join("\n")}\n${"word ".repeat(19)}words`;
const storedLongLabel = "word word word word…";
const amazonItem = (goal: string): MockItem => ({ id: "amz-1", platform: "amazon", goal });

// The TC-001 table of internal/service/purchase_goal_limit_test.go, with the same literal inputs.
const limitTable: [string, string, boolean][] = [
  ["300 ASCII characters", "a".repeat(300), true],
  ["300 accented letters", "é".repeat(300), true],
  ["300 emoji", "😀".repeat(300), true],
  ["3 lines", "a\nb\nc", true],
  ["3 lines and a trailing break", "a\nb\nc\n", true],
  ["300 characters with surrounding spaces and breaks", `     \n${"a".repeat(300)}     \n`, true],
  ["300 characters on 2 lines", `${"a".repeat(150)}\n${"a".repeat(149)}`, true],
  ["empty", "", true],
  ["whitespace only", "  \n ", true],
  ["3 lines with CRLF", "a\r\nb\r\nc", true],
  ["surrounding tabs", `\t${"a".repeat(300)}\t`, true],
  ["301 ASCII characters", "a".repeat(301), false],
  ["301 emoji", "😀".repeat(301), false],
  ["4 lines", "a\nb\nc\nd", false],
  ["4 lines with an empty line", "a\n\nb\nc", false],
  ["301 characters on 3 lines", `${"a".repeat(100)}\n${"a".repeat(100)}\n${"a".repeat(99)}`, false],
  ["4 lines with CRLF", "a\r\nb\r\nc\r\nd", false],
  ["4 lines with CR", "a\rb\rc\rd", false],
  ["297 letters and 2 CRLF on 3 lines", `${"a".repeat(99)}\r\n${"a".repeat(99)}\r\n${"a".repeat(99)}`, false],
];

async function expectOverLimit(scope: Page | Locator, field: Locator) {
  await expect(field).toHaveAttribute("aria-invalid", "true");
  await expect(scope.getByText(goalLimitMessage, { exact: true })).toBeVisible();
}

async function expectWithinLimit(scope: Page | Locator, field: Locator, helper: string) {
  await expect(field).not.toHaveAttribute("aria-invalid", "true");
  await expect(scope.getByText(goalLimitMessage, { exact: true })).toHaveCount(0);
  await expect(scope.getByText(helper, { exact: true })).toBeVisible();
}

const addButton = (dialog: Locator) => dialog.getByRole("button", { name: "Add item", exact: true });
const freeAddField = (dialog: Locator) => dialog.getByRole("textbox", { name: "Purchase goal (optional)" });
const freeDetailField = (page: Page) => page.getByRole("textbox", { name: "Purchase goal", exact: true });

test.describe("issue #412 client rules", () => {
  for (const [name, goal, accepted] of limitTable) {
    test(`TC-002 the client limit ${accepted ? "accepts" : "refuses"} ${name}`, () => {
      expect(isGoalWithinLimit(goal)).toBe(accepted);
    });
  }

  test("TC-020 withGoal places a missing goal before the first server goal after it", () => {
    expect(withGoal(["dessin", "ecran", "écran", "Œuvre", "zoom"], "ordinateur")).toEqual(["dessin", "ecran", "écran", "Œuvre", "ordinateur", "zoom"]);
    expect(withGoal(["dessin", "ecran", "Œuvre", "ordinateur", "zoom"], "écran")).toEqual(["dessin", "ecran", "écran", "Œuvre", "ordinateur", "zoom"]);
    expect(withGoal(["browsing", "gaming"], "Gaming")).toEqual(["browsing", "Gaming", "gaming"]);
  });

  test("TC-020 withGoal corner cases: present, empty, last, empty list, input kept", () => {
    const list = ["browsing", "gaming"];
    expect(withGoal(list, "gaming")).toEqual(["browsing", "gaming"]);
    expect(withGoal(list, "")).toEqual(["browsing", "gaming"]);
    expect(withGoal(list, "zoom")).toEqual(["browsing", "gaming", "zoom"]);
    expect(withGoal([], "Gaming")).toEqual(["Gaming"]);
    expect(list).toEqual(["browsing", "gaming"]);
  });
});

test.describe("issue #412 goal limit", () => {
  test("TC-011 the add form helper texts state the limit, in both modes", async ({ page, context }) => {
    await mockGoalsApi(context);
    await page.goto("/");
    let dialog = await openAddForm(page);
    await expect(freeAddField(dialog)).toBeVisible();
    await expect(dialog.getByText(freeTextHelper, { exact: true })).toBeVisible();

    await context.unrouteAll({ behavior: "ignoreErrors" });
    await mockGoalsApi(context, { otherGoals: ["Gaming"] });
    await page.goto("/");
    dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "Gaming");
    await expect(dialog.getByText(goalTextHelper, { exact: true })).toBeVisible();
  });

  for (const [kind, item] of [["LeBoncoin", itemA], ["Amazon", amazonItem]] as const) {
    test(`TC-012 ${kind} details: helper texts state the limit`, async ({ page, context }) => {
      await mockGoalsApi(context, { items: [item("")] });
      await page.goto(`/items/${item("").id}`);
      await expect(freeDetailField(page)).toBeVisible();
      await expect(page.getByText(freeTextHelper, { exact: true })).toBeVisible();
      await expect(page.getByText(goalLimitMessage, { exact: true })).toHaveCount(0);

      await context.unrouteAll({ behavior: "ignoreErrors" });
      await mockGoalsApi(context, { items: [item("Gaming")], otherGoals: ["Office"] });
      await page.goto(`/items/${item("").id}`);
      await expect(goalText(page)).toHaveValue("Gaming");
      await expect(page.getByText(goalTextHelper, { exact: true })).toBeVisible();
      await expect(page.getByText(goalLimitMessage, { exact: true })).toHaveCount(0);
    });
  }

  test("TC-013 301 characters in the add form: invalid, kept, Add item disabled; 300 are sent", async ({ page, context }) => {
    const api = await mockGoalsApi(context);
    await page.goto("/");
    const dialog = await openAddForm(page);
    const field = freeAddField(dialog);
    await field.fill("a".repeat(301));
    await expectOverLimit(dialog, field);
    await expect(dialog.getByText(freeTextHelper, { exact: true })).toHaveCount(0);
    await expect(field).toHaveValue("a".repeat(301));
    await expect(addButton(dialog)).toBeDisabled();
    await addButton(dialog).click({ force: true });
    await dialog.getByRole("textbox", { name: "Listing URL" }).press("Enter");
    await page.waitForTimeout(200);
    expect(api.posts).toEqual([]);
    await field.press("End");
    await field.press("Backspace");
    await expectWithinLimit(dialog, field, freeTextHelper);
    await expect(addButton(dialog)).toBeEnabled();
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "a".repeat(300) }]);
  });

  test("TC-013 a fourth line typed with the keyboard is invalid; removing it is valid", async ({ page, context }) => {
    await mockGoalsApi(context);
    await page.goto("/");
    const dialog = await openAddForm(page);
    const field = freeAddField(dialog);
    await field.focus();
    await page.keyboard.type("a");
    for (const letter of ["b", "c", "d"]) {
      await page.keyboard.press("Enter");
      await page.keyboard.type(letter);
    }
    await expect(field).toHaveValue("a\nb\nc\nd");
    await expectOverLimit(dialog, field);
    await expect(addButton(dialog)).toBeDisabled();
    await page.keyboard.press("Backspace");
    await page.keyboard.press("Backspace");
    await expectWithinLimit(dialog, field, freeTextHelper);
    await expect(addButton(dialog)).toBeEnabled();
  });

  for (const [name, goal, valid] of [
    ["300 characters and a trailing line break", `${"a".repeat(300)}\n`, true],
    ["300 emoji", "😀".repeat(300), true],
    ["301 emoji", "😀".repeat(301), false],
  ] as const) {
    test(`TC-013 the add form counts ${name} as ${valid ? "valid" : "invalid"}`, async ({ page, context }) => {
      await mockGoalsApi(context);
      await page.goto("/");
      const dialog = await openAddForm(page);
      const field = freeAddField(dialog);
      await field.fill(goal);
      if (valid) {
        await expectWithinLimit(dialog, field, freeTextHelper);
        await expect(addButton(dialog)).toBeEnabled();
      } else {
        await expectOverLimit(dialog, field);
        await expect(addButton(dialog)).toBeDisabled();
      }
    });
  }

  for (const [kind, item] of [["LeBoncoin", itemA], ["Amazon", amazonItem]] as const) {
    test(`TC-014 ${kind} details: 4 lines disable Save goal, 3 lines save`, async ({ page, context }) => {
      const api = await mockGoalsApi(context, { items: [item("old")] });
      await page.goto(`/items/${item("").id}`);
      const field = goalText(page);
      await expect(field).toHaveValue("old");
      await field.fill("a\nb\nc\nd");
      await expectOverLimit(page, field);
      await expect(field).toHaveValue("a\nb\nc\nd");
      await expect(saveGoal(page)).toBeDisabled();
      expect(api.puts).toEqual([]);
      await field.fill("a\nb\nc");
      await expectWithinLimit(page, field, goalTextHelper);
      await expect(saveGoal(page)).toBeEnabled();
      await saveGoal(page).click();
      await expect(page.getByText(/^Purchase goal saved\./)).toBeVisible();
      expect(api.puts).toEqual([{ id: item("").id, purchaseGoal: "a\nb\nc" }]);
    });
  }

  test("TC-014 details: over-limit New goal text and edited existing goal disable Save goal", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("old")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await choose(page, detailChoice(page), "New goal");
    await goalText(page).fill("a\nb\nc\nd");
    await expectOverLimit(page, goalText(page));
    await expect(saveGoal(page)).toBeDisabled();
    await choose(page, detailChoice(page), "Office");
    await goalText(page).fill(`Office ${"a".repeat(300)}`);
    await expectOverLimit(page, goalText(page));
    await expect(saveGoal(page)).toBeDisabled();
    await goalText(page).fill("old");
    await choose(page, detailChoice(page), "old");
    await expect(saveGoal(page)).toBeDisabled();
    expect(api.puts).toEqual([]);
  });

  test("TC-015 a stored over-limit goal is shown in full and invalid; No goal or another goal enables Save goal (#459 TC-005)", async ({ page, context }) => {
    await mockGoalsApi(context, { items: [itemA(storedLongGoal)], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await expect(goalText(page)).toHaveValue(storedLongGoal);
    await expectOverLimit(page, goalText(page));
    await expect(saveGoal(page)).toBeDisabled();
    await choose(page, detailChoice(page), "No goal");
    await expect(goalText(page)).toHaveCount(0);
    await expect(page.getByText(goalLimitMessage, { exact: true })).toHaveCount(0);
    await expect(saveGoal(page)).toBeEnabled();
    await choose(page, detailChoice(page), storedLongLabel);
    await expect(saveGoal(page)).toBeDisabled();
    await choose(page, detailChoice(page), "Office");
    await expect(saveGoal(page)).toBeEnabled();
    await choose(page, detailChoice(page), storedLongLabel);
    await goalText(page).fill("word word");
    await expectWithinLimit(page, goalText(page), goalTextHelper);
    await expect(saveGoal(page)).toBeEnabled();
  });

  test("TC-016 an over-limit existing goal chosen in the add form disables Add item", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming", storedLongGoal] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), storedLongLabel);
    await expect(goalText(dialog)).toHaveValue(storedLongGoal);
    await expectOverLimit(dialog, goalText(dialog));
    await expect(addButton(dialog)).toBeDisabled();
    await choose(page, addChoice(dialog), "Gaming");
    await expect(addButton(dialog)).toBeEnabled();
    await choose(page, addChoice(dialog), storedLongLabel);
    await expect(addButton(dialog)).toBeDisabled();
    await choose(page, addChoice(dialog), "No goal");
    await expect(addButton(dialog)).toBeEnabled();
    await choose(page, addChoice(dialog), storedLongLabel);
    await goalText(dialog).fill("word word");
    await expect(addButton(dialog)).toBeEnabled();
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "word word" }]);
  });

  test("TC-017 a refused add shows the limit message and keeps the form (free text)", async ({ page, context }) => {
    await mockGoalsApi(context, { rejectGoal: true });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await freeAddField(dialog).fill("Gaming");
    await addButton(dialog).click();
    await expect(dialog.getByText("Could not add item")).toBeVisible();
    await expect(dialog.getByText(goalLimitMessage).first()).toBeVisible();
    await expect(dialog.getByRole("textbox", { name: "Listing URL" })).toHaveValue(lbcUrl);
    await expect(freeAddField(dialog)).toHaveValue("Gaming");
  });

  test("TC-017 a refused add shows the limit message and keeps the form (drop-down)", async ({ page, context }) => {
    await mockGoalsApi(context, { otherGoals: ["Gaming"], rejectGoal: true });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "Gaming");
    await addButton(dialog).click();
    await expect(dialog.getByText("Could not add item")).toBeVisible();
    await expect(dialog.getByText(goalLimitMessage).first()).toBeVisible();
    await expect(dialog.getByRole("textbox", { name: "Listing URL" })).toHaveValue(lbcUrl);
    await expect(selectedValue(addChoice(dialog))).toHaveText("Gaming");
    await expect(goalText(dialog)).toHaveValue("Gaming");
  });

  for (const [kind, item] of [["LeBoncoin", itemA], ["Amazon", amazonItem]] as const) {
    test(`TC-018 ${kind} details: a refused save shows the limit message and keeps the choice`, async ({ page, context }) => {
      await mockGoalsApi(context, { items: [item("Gaming")], otherGoals: ["Office"], rejectGoal: true });
      await page.goto(`/items/${item("").id}`);
      await choose(page, detailChoice(page), "Office");
      await saveGoal(page).click();
      await expect(page.getByText("Could not save purchase goal")).toBeVisible();
      await expect(page.getByText(goalLimitMessage).first()).toBeVisible();
      await expect(selectedValue(detailChoice(page))).toHaveText("Office");
      await expect(goalText(page)).toHaveValue("Office");
      await page.reload();
      await expect(selectedValue(detailChoice(page))).toHaveText("Gaming");
    });
  }
});

test.describe("issue #412 goal choice clean-up", () => {
  test("TC-021 the item's goal missing from a stale list is placed by the server order", async ({ page, context }) => {
    await mockGoalsApi(context, { items: [itemA("Gaming")], staleGoals: ["browsing", "gaming"] });
    await page.goto(`/items/${baseItem.id}`);
    await expect(selectedValue(detailChoice(page))).toHaveText("Gaming");
    await expectOptions(page, detailChoice(page), ["No goal", "browsing", "Gaming", "gaming", "New goal"]);
  });

  test("TC-022 text typed before the drop-down appears stays a New goal and is saved", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("")] });
    api.running = true; // the details page polls the item while a review runs
    await page.goto(`/items/${baseItem.id}`);
    await freeDetailField(page).fill("Office");
    api.items[0].goal = "Gaming";
    await expect(selectedValue(detailChoice(page))).toHaveText("New goal", { timeout: 10_000 });
    await expect(goalText(page)).toHaveValue("Office");
    await saveGoal(page).click();
    await expect(page.getByText(/^Purchase goal saved\./)).toBeVisible();
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "Office" }]);
  });

  test("TC-023 a failed first load gives the free-text field", async ({ page, context }) => {
    await mockGoalsApi(context, { items: [itemA("")], otherGoals: ["Office"], goalsReply: "fail" });
    await page.goto(`/items/${baseItem.id}`);
    await expect(freeDetailField(page)).toBeVisible();
    await expect(detailChoice(page)).toHaveCount(0);
  });

  test("TC-023 a failed reload keeps the goals without a loading indicator", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await expect(selectedValue(detailChoice(page))).toHaveText("Gaming");
    api.goalsReply = "fail";
    const before = api.goalRequests;
    await choose(page, detailChoice(page), "Office");
    await saveGoal(page).click();
    await expect(page.getByText(/^Purchase goal saved\./)).toBeVisible();
    await expect.poll(() => api.goalRequests).toBe(before + 1);
    await expect(page.getByText("Loading your purchase goals…").filter({ visible: true })).toHaveCount(0);
    // The list loaded before the save is kept: "Gaming" is no longer any item's goal.
    await expectOptions(page, detailChoice(page), ["No goal", "Gaming", "Office", "New goal"]);
  });

  test("TC-023 a successful reload shows the new goals without a loading indicator", async ({ page, context }) => {
    const otherGoals = ["Office"];
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals });
    await page.goto(`/items/${baseItem.id}`);
    await expect(selectedValue(detailChoice(page))).toHaveText("Gaming");
    otherGoals.push("Hiking");
    const before = api.goalRequests;
    await choose(page, detailChoice(page), "Office");
    await saveGoal(page).click();
    await expect(page.getByText(/^Purchase goal saved\./)).toBeVisible();
    await expect.poll(() => api.goalRequests).toBe(before + 1);
    await expect(page.getByText("Loading your purchase goals…").filter({ visible: true })).toHaveCount(0);
    await expectOptions(page, detailChoice(page), ["No goal", "Hiking", "Office", "New goal"]);
  });

  test("TC-023 an older reload answering after a newer one is ignored", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await expect(selectedValue(detailChoice(page))).toHaveText("Gaming");
    api.goalsReply = "hold";
    await choose(page, detailChoice(page), "Office");
    await saveGoal(page).click();
    await expect(page.getByText(/^Purchase goal saved\./)).toBeVisible();
    await expect.poll(() => heldGoalRoutes.length).toBe(1);
    await choose(page, detailChoice(page), "Gaming");
    await saveGoal(page).click();
    await expect.poll(() => heldGoalRoutes.length).toBe(2);
    const [older, newer] = heldGoalRoutes.splice(0);
    await newer.fulfill({ json: { purchaseGoals: ["Gaming", "Newer", "Office"] } });
    await expectOptions(page, detailChoice(page), ["No goal", "Gaming", "Newer", "Office", "New goal"]);
    await older.fulfill({ json: { purchaseGoals: ["Gaming", "Office", "Older"] } });
    await page.waitForTimeout(300);
    await expectOptions(page, detailChoice(page), ["No goal", "Gaming", "Newer", "Office", "New goal"]);
  });

  test("TC-023 an answer for a closed add form is ignored", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Fresh"], goalsReply: "hold" });
    await page.goto("/");
    let dialog = await openAddForm(page);
    await expect(dialog.getByText("Loading your purchase goals…")).toBeVisible();
    await expect.poll(() => heldGoalRoutes.length).toBe(1);
    await dialog.getByRole("button", { name: "Cancel" }).click();
    await expect(dialog).toBeHidden();
    dialog = await openAddForm(page);
    await expect.poll(() => heldGoalRoutes.length).toBe(2);
    const [closed, current] = heldGoalRoutes.splice(0);
    await closed.fulfill({ json: { purchaseGoals: ["Stale"] } });
    await page.waitForTimeout(300);
    await expect(dialog.getByText("Loading your purchase goals…")).toBeVisible();
    await expect(addChoice(dialog)).toHaveCount(0);
    await current.fulfill({ json: { purchaseGoals: api.goals() } });
    await expectOptions(page, addChoice(dialog), ["No goal", "Fresh", "New goal"]);
  });

  test("TC-026 existing goal choice examples keep their options and order", async ({ page, context }) => {
    await mockGoalsApi(context, { otherGoals: ["browsing", "Gaming", "gaming", "photo editing"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await expectOptions(page, addChoice(dialog), ["No goal", "browsing", "Gaming", "gaming", "photo editing", "New goal"]);
  });
});

// Issue #459: text typed in "Goal text" right after choosing a goal stays.
test.describe("issue #459 typing right after choosing a goal", () => {
  test("#459 TC-001 details: typing right after re-selecting the over-limit goal stays and is saved", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA(storedLongGoal)], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await expect(goalText(page)).toHaveValue(storedLongGoal);
    await choose(page, detailChoice(page), "Office");
    await pickAndType(page, detailChoice(page), storedLongLabel, "word word");
    await expect(page.getByRole("option")).toHaveCount(0);
    await expect(selectedValue(detailChoice(page))).toHaveText(storedLongLabel);
    await expect(goalText(page)).toHaveValue("word word");
    await expectWithinLimit(page, goalText(page), goalTextHelper);
    await expect(saveGoal(page)).toBeEnabled();
    await saveGoal(page).click();
    await expect(page.getByText(/^Purchase goal saved\./)).toBeVisible();
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "word word" }]);
  });

  test("#459 TC-002 add form: an existing goal selected, then text typed at once is sent", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming", "Office"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "Gaming");
    await pickAndType(page, addChoice(dialog), "Office", "word word");
    await expect(page.getByRole("option")).toHaveCount(0);
    await expect(selectedValue(addChoice(dialog))).toHaveText("Office");
    await expect(goalText(dialog)).toHaveValue("word word");
    await expect(addButton(dialog)).toBeEnabled();
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "word word" }]);
  });

  test("#459 TC-002 add form: pasting right after choosing an existing goal keeps the pasted text", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming", "Office"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    // "No goal" shows no "Goal text" field, so choose a goal first to show it.
    await choose(page, addChoice(dialog), "Gaming");
    // A paste sets the whole value in one input event; pickAndType does exactly that in the same
    // task as the option click, so the paste lands before any late selection callback.
    await pickAndType(page, addChoice(dialog), "Office", "pasted goal text");
    await expect(page.getByRole("option")).toHaveCount(0);
    await expect(selectedValue(addChoice(dialog))).toHaveText("Office");
    await expect(goalText(dialog)).toHaveValue("pasted goal text");
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "pasted goal text" }]);
  });

  test("#459 TC-003 selecting the already-selected goal, then typing at once, keeps the text", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Office")], otherGoals: ["Gaming"] });
    await page.goto(`/items/${baseItem.id}`);
    await expect(selectedValue(detailChoice(page))).toHaveText("Office");
    await pickAndType(page, detailChoice(page), "Office", "word word");
    await expect(page.getByRole("option")).toHaveCount(0);
    await expect(goalText(page)).toHaveValue("word word");
    await expect(saveGoal(page)).toBeEnabled();
    await saveGoal(page).click();
    await expect(page.getByText(/^Purchase goal saved\./)).toBeVisible();
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "word word" }]);
  });

  test("#459 TC-004 add form: New goal then typing at once keeps the text; a later selection replaces it", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { otherGoals: ["Gaming", "Office"] });
    await page.goto("/");
    const dialog = await openAddForm(page);
    await choose(page, addChoice(dialog), "Gaming");
    await pickAndType(page, addChoice(dialog), "New goal", "word word");
    await expect(page.getByRole("option")).toHaveCount(0);
    await expect(selectedValue(addChoice(dialog))).toHaveText("New goal");
    await expect(goalText(dialog)).toHaveValue("word word");
    await expect(goalText(dialog)).not.toHaveAttribute("aria-invalid", "true");
    await expect(addButton(dialog)).toBeEnabled();
    await choose(page, addChoice(dialog), "Office");
    await expect(goalText(dialog)).toHaveValue("Office");
    await pickAndType(page, addChoice(dialog), "New goal", "word word");
    await expect(page.getByRole("option")).toHaveCount(0);
    await expect(goalText(dialog)).toHaveValue("word word");
    await submitAddForm(dialog);
    expect(api.posts).toEqual([{ url: lbcUrl, purchaseGoal: "word word" }]);
  });

  test("#459 TC-004 details: New goal then typing at once keeps the text and saves it", async ({ page, context }) => {
    const api = await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await expect(goalText(page)).toHaveValue("Gaming");
    await pickAndType(page, detailChoice(page), "New goal", "word word");
    await expect(page.getByRole("option")).toHaveCount(0);
    await expect(selectedValue(detailChoice(page))).toHaveText("New goal");
    await expect(goalText(page)).toHaveValue("word word");
    await expect(goalText(page)).not.toHaveAttribute("aria-invalid", "true");
    await saveGoal(page).click();
    await expect(page.getByText(/^Purchase goal saved\./)).toBeVisible();
    expect(api.puts).toEqual([{ id: baseItem.id, purchaseGoal: "word word" }]);
  });

  test("#459 TC-008 a new selection after typing still replaces the text", async ({ page, context }) => {
    await mockGoalsApi(context, { items: [itemA("Gaming")], otherGoals: ["Office"] });
    await page.goto(`/items/${baseItem.id}`);
    await choose(page, detailChoice(page), "Office");
    await goalText(page).fill("word word");
    await expect(goalText(page)).toHaveValue("word word");
    await choose(page, detailChoice(page), "Gaming");
    await expect(goalText(page)).toHaveValue("Gaming");
  });
});
