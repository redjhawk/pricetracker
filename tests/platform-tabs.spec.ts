import { expect, test, type BrowserContext, type Page } from "@playwright/test";
import { createServer, type Server } from "node:http";
import { existsSync, readFileSync, readdirSync, statSync } from "node:fs";
import type { AddressInfo } from "node:net";
import { extname, join, normalize } from "node:path";

const timestamp = "2026-10-03T08:00:00Z";
const price = { amountCents: 1299, currency: "EUR", timestamp };
const usedPrice = { ...price, amountCents: 899, condition: "good", conditionLabel: "Bon état" };
const amazon = {
  id: "amazon-one", title: "Amazon headphones", platform: "amazon",
  listingId: "B09XS7JWHH", asin: "B09XS7JWHH", marketplace: "amazon.de",
  url: "https://www.amazon.de/dp/B09XS7JWHH", thumbnailUrl: null,
  status: "active", latestPrice: price, lastThreeDetections: [price],
  secondHandOffer: {
    status: "available", latestDetection: usedPrice,
    lastThreeDetections: [usedPrice], lastCheckedAt: timestamp,
  },
  lastAttempt: { result: "success", timestamp, message: null },
  nextCheckAt: null, addedAt: timestamp, purchaseGoal: "",
};
const leboncoin = {
  ...amazon, id: "leboncoin-one", title: "LeBoncoin bicycle", platform: "leboncoin",
  listingId: "1234567890", asin: null, marketplace: "leboncoin.fr",
  url: "https://www.leboncoin.fr/ad/velos/1234567890", secondHandOffer: null,
};
type FixtureItem = Omit<typeof amazon, "title" | "thumbnailUrl" | "asin" | "secondHandOffer" | "latestPrice"> & {
  title: string | null;
  thumbnailUrl: string | null;
  asin: string | null;
  secondHandOffer: (Omit<typeof amazon.secondHandOffer, "latestDetection"> & {
    latestDetection: typeof usedPrice | null;
  }) | null;
  latestPrice: typeof price | null;
};

const unexpectedRequests = new WeakMap<BrowserContext, string[]>();

test.afterEach(async ({ context }) => {
  expect(unexpectedRequests.get(context)).toEqual([]);
});

async function mockApi(context: BrowserContext, initialItems: FixtureItem[] = [amazon, leboncoin]) {
  const state = {
    items: structuredClone(initialItems),
    listError: false,
    refreshError: false,
    listGate: Promise.resolve(),
    requests: [] as { method: string; path: string; body: string | null }[],
    unexpected: [] as string[],
    addedItem: { ...leboncoin, id: "leboncoin-added", title: "Added bicycle", status: "pending",
      listingId: "1234567891", url: "https://www.leboncoin.fr/ad/velos/1234567891",
      latestPrice: null, lastThreeDetections: [],
      lastAttempt: { result: "pending", timestamp, message: null } } as FixtureItem,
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
    if (url.pathname === "/api/v1/auth/session") return route.fulfill({ json: { mode: "open", user: null } });
    // Issue #304: the add form and the details page load the existing purchase goals.
    if (url.pathname === "/api/v1/purchase-goals") return route.fulfill({ json: { purchaseGoals: [] } });
    const method = request.method();
    const path = url.pathname + url.search;
    state.requests.push({ method, path, body: request.postData() });
    if (method === "GET" && path === "/api/v1/items") {
      await state.listGate;
      await route.fulfill(state.listError
        ? { status: 500, json: { error: { code: "TEST_FAILURE", message: "Fixture retrieval failed." } } }
        : { json: { items: state.items } });
    } else if (method === "POST" && path === "/api/v1/items/refresh") {
      if (state.refreshError) {
        await route.fulfill({ status: 500, json: { error: { code: "TEST_FAILURE", message: "Fixture refresh failed." } } });
      } else {
        state.items = state.items.map((item) => ({ ...item, status: "pending" }));
        await route.fulfill({ status: 202, json: { requestedAt: timestamp, itemsQueued: state.items.length } });
      }
    } else if (method === "POST" && path === "/api/v1/items") {
      expect(request.postDataJSON()).toEqual({ url: state.addedItem.url, purchaseGoal: "" });
      state.items.unshift(state.addedItem);
      await route.fulfill({ status: 201, json: state.addedItem });
    } else {
      const item = state.items.find((entry) => path === `/api/v1/items/${entry.id}`);
      if (item && method === "GET") {
        await route.fulfill({ json: { ...item, priceHistory: item.lastThreeDetections,
          secondHandOffer: item.secondHandOffer && { ...item.secondHandOffer, priceHistory: item.secondHandOffer.lastThreeDetections } } });
      } else if (item && method === "DELETE") {
        state.items = state.items.filter((entry) => entry.id !== item.id);
        await route.fulfill({ status: 204 });
      } else {
        state.unexpected.push(`${method} ${path}`);
        await route.abort();
      }
    }
  });
  return state;
}

test("core: separate platform rows and five/four-column tables", async ({ page, context }) => {
  const api = await mockApi(context, [amazon, leboncoin, { ...amazon, id: "amazon-two", title: "Second Amazon item" }]);
  await page.goto("/");
  await expect(page.getByRole("tab", { name: "Amazon", exact: true })).toBeVisible();
  await expect(page.getByRole("tab", { name: "Amazon", exact: true })).toHaveAttribute("aria-selected", "true");
  await expect(page.getByRole("tab", { name: "LeBoncoin", exact: true })).toBeVisible();
  await expect(page.getByRole("columnheader")).toHaveCount(5);
  await expect(page.getByRole("table").getByRole("button", { name: /Amazon headphones|Second Amazon item/ })).toHaveText(["Amazon headphones", "Second Amazon item"]);
  await expect(page.getByRole("button", { name: "LeBoncoin bicycle", exact: true })).toHaveCount(0);
  await page.getByRole("tab", { name: "LeBoncoin", exact: true }).click();
  await expect(page.getByRole("columnheader")).toHaveCount(4);
  await expect(page.getByRole("columnheader", { name: "Amazon second-hand offer" })).toHaveCount(0);
  await expect(page.getByRole("row").nth(1).getByRole("cell")).toHaveCount(4);
  await expect(page.getByRole("button", { name: "LeBoncoin bicycle", exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Amazon headphones", exact: true })).toHaveCount(0);
  expect(api.unexpected).toEqual([]);
});

test("search stays scoped and retained across tabs", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  const search = page.getByRole("textbox", { name: "Search tracked items" });
  for (const query of ["  HEADPHONES ", "B09XS7JWHH", "amazon.de", "AMAZON"]) {
    await search.fill(query);
    await expect(page.getByRole("button", { name: "Amazon headphones", exact: true })).toBeVisible();
  }
  await search.fill(" BICYCLE ");
  await expect(page.getByRole("cell", { name: "No items match your search." })).toHaveAttribute("colspan", "5");
  await page.getByRole("tab", { name: "LeBoncoin" }).click();
  await expect(search).toHaveValue(" BICYCLE ");
  await expect(page.getByRole("button", { name: "LeBoncoin bicycle", exact: true })).toBeVisible();
  await search.fill("B09XS7JWHH");
  await expect(page.getByRole("cell", { name: "No items match your search." })).toHaveAttribute("colspan", "4");
  await search.fill("1234567890");
  await expect(page.getByRole("button", { name: "LeBoncoin bicycle", exact: true })).toBeVisible();
  await search.fill("");
  await expect(page.getByRole("row")).toHaveCount(2);
  await expect(page.getByText("2 items tracked", { exact: false })).toBeVisible();
  expect(api.requests.every(({ method, path }) => method === "GET" && path === "/api/v1/items")).toBe(true);
});

test("both tabs remain available for empty platform and collection", async ({ page, context }) => {
  const api = await mockApi(context, [leboncoin]);
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "No Amazon items tracked yet" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Refresh all prices" })).toBeEnabled();
  await page.getByRole("tab", { name: "LeBoncoin" }).click();
  await expect(page.getByRole("table")).toBeVisible();
  api.items = [];
  await page.reload();
  await expect(page.getByRole("heading", { name: "No items tracked yet" })).toBeVisible();
  await expect(page.getByRole("tab")).toHaveCount(2);
  await expect(page.getByRole("button", { name: "Refresh all prices" })).toBeDisabled();
  await page.getByRole("tab", { name: "LeBoncoin" }).click();
  await expect(page.getByRole("button", { name: "Add your first item" })).toBeVisible();
});

test("loading and retrieval errors take precedence over platform emptiness", async ({ page, context }) => {
  const api = await mockApi(context, []);
  let release!: () => void;
  api.listGate = new Promise<void>((resolve) => { release = resolve; });
  await page.goto("/");
  await page.getByRole("tab", { name: "LeBoncoin" }).click();
  await expect(page.getByText("Loading tracked items…", { exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: /No .*items tracked/ })).toHaveCount(0);
  api.listError = true;
  release();
  await expect(page.getByText("Could not load tracked items", { exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: /No .*items tracked/ })).toHaveCount(0);
  api.listError = false;
  api.items = [leboncoin];
  await page.getByRole("button", { name: "Retry", exact: true }).click();
  await expect(page.getByRole("button", { name: "LeBoncoin bicycle", exact: true })).toBeVisible();
  await expect(page.getByRole("tab", { name: "LeBoncoin" })).toHaveAttribute("aria-selected", "true");
});

test("global refresh reports all queued items and polling preserves selection", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  await page.getByRole("tab", { name: "LeBoncoin" }).click();
  await page.getByRole("textbox", { name: "Search tracked items" }).fill("bicycle");
  api.refreshError = true;
  await page.getByRole("button", { name: "Refresh all prices" }).click();
  await expect(page.getByText("Could not refresh prices", { exact: true })).toBeVisible();
  api.refreshError = false;
  await page.getByRole("button", { name: "Refresh all prices" }).click();
  await expect(page.getByText("Refreshing prices for 2 items…", { exact: true })).toBeVisible();
  expect(api.requests.filter(({ method }) => method === "POST")).toEqual([
    { method: "POST", path: "/api/v1/items/refresh", body: null },
    { method: "POST", path: "/api/v1/items/refresh", body: null },
  ]);
  api.items = [amazon, { ...leboncoin, title: "Updated bicycle" }];
  await expect(page.getByRole("button", { name: "Updated bicycle", exact: true })).toBeVisible({ timeout: 10000 });
  await expect(page.getByRole("tab", { name: "LeBoncoin" })).toHaveAttribute("aria-selected", "true");
  await expect(page.getByRole("textbox", { name: "Search tracked items" })).toHaveValue("bicycle");
  await expect(page.getByRole("button", { name: "Refresh all prices" })).toBeEnabled();
});

test("details, adding and deleting retain platform selection; reload resets it", async ({ page, context }) => {
  const api = await mockApi(context);
  await page.goto("/");
  await page.getByRole("button", { name: "Add item", exact: true }).first().click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("textbox", { name: "Listing URL" }).fill(api.addedItem.url);
  await dialog.getByRole("button", { name: "Add item", exact: true }).click();
  await expect(dialog).toBeHidden();
  await expect(page.getByRole("tab", { name: "Amazon", exact: true })).toHaveAttribute("aria-selected", "true");
  await expect(page.getByRole("button", { name: "Added bicycle", exact: true })).toHaveCount(0);
  await page.getByRole("tab", { name: "LeBoncoin" }).click();
  await expect(page.getByRole("button", { name: "Added bicycle", exact: true })).toBeVisible();
  await page.getByRole("button", { name: "LeBoncoin bicycle", exact: true }).click();
  await expect(page).toHaveURL("/items/leboncoin-one");
  await page.getByRole("button", { name: "Tracked items", exact: true }).click();
  await expect(page.getByRole("tab", { name: "LeBoncoin" })).toHaveAttribute("aria-selected", "true");
  for (const title of ["Added bicycle", "LeBoncoin bicycle"]) {
    await page.getByRole("row").filter({ has: page.getByRole("button", { name: title, exact: true }) }).getByRole("button", { name: "Options", exact: true }).click();
    await page.getByRole("menuitem", { name: "Delete", exact: true }).click();
    await page.getByRole("dialog").getByRole("button", { name: "Delete", exact: true }).click();
    await expect(page.getByRole("dialog")).toBeHidden();
  }
  await expect(page.getByRole("heading", { name: "No LeBoncoin items tracked yet" })).toBeVisible();
  await page.reload();
  await expect(page.getByRole("tab", { name: "Amazon", exact: true })).toHaveAttribute("aria-selected", "true");
});

test("existing prices, statuses and Amazon offer states survive the split", async ({ page, context }) => {
  const offers = [
    { ...amazon, status: "stale" },
    { ...amazon, id: "pending", title: null, status: "pending", latestPrice: null, lastThreeDetections: [],
      secondHandOffer: { ...amazon.secondHandOffer, status: "pending", latestDetection: null } },
    { ...amazon, id: "unavailable", title: "Unavailable item", status: "unavailable",
      secondHandOffer: { ...amazon.secondHandOffer, status: "not_found" } },
    { ...amazon, id: "failed", title: "Failed item", status: "retrieval_error",
      secondHandOffer: { ...amazon.secondHandOffer, status: "check_error" } },
    { ...amazon, id: "never-found", title: "No offer yet",
      secondHandOffer: { ...amazon.secondHandOffer, status: "check_error", latestDetection: null } },
  ];
  await mockApi(context, [...offers, { ...leboncoin, latestPrice: { ...price, amountCents: 0 }, lastThreeDetections: [{ ...price, amountCents: 0 }] }]);
  await page.goto("/");
  for (const text of ["Bon état", "Checking Amazon offers…", "No Amazon offer", "Latest check failed", "Amazon offer check unavailable", "Awaiting first price", "Stale", "Pending", "Unavailable", "Retrieval error"]) {
    await expect(page.getByText(text, { exact: true })).toBeVisible();
  }
  await expect(page.getByRole("button", { name: "Title unavailable", exact: true })).toBeVisible();
  await expect(page.getByRole("row").filter({ has: page.getByRole("button", { name: "Failed item", exact: true }) })).toContainText("12,99");
  await page.getByRole("tab", { name: "LeBoncoin" }).click();
  await expect(page.getByText("Gratuit", { exact: true })).toBeVisible();
  await expect(page.getByRole("cell")).toHaveCount(4);
});

test("Carbon keyboard navigation and the narrow stacked table preserve access", async ({ page, context }) => {
  await mockApi(context);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/");
  const amazonTab = page.getByRole("tab", { name: "Amazon", exact: true });
  const leboncoinTab = page.getByRole("tab", { name: "LeBoncoin" });
  await amazonTab.focus();
  await page.keyboard.press("ArrowRight");
  await expect(leboncoinTab).toBeFocused();
  await expect(leboncoinTab).toHaveAttribute("aria-selected", "true");
  await expect(page.getByRole("tabpanel", { name: "LeBoncoin" })).toHaveAttribute("id", await leboncoinTab.getAttribute("aria-controls") ?? "");
  await page.keyboard.press("Home");
  await expect(amazonTab).toBeFocused();
  await page.keyboard.press("End");
  await expect(leboncoinTab).toBeFocused();
  expect(await leboncoinTab.evaluate((node) => getComputedStyle(node).outlineStyle)).not.toBe("none");
  await page.keyboard.press("Tab");
  await expect(page.getByRole("textbox", { name: "Search tracked items" })).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(page.getByRole("button", { name: "LeBoncoin bicycle", exact: true })).toBeFocused();
  const identity = page.getByText("leboncoin.fr · 1234567890", { exact: true });
  await expect(identity).toBeVisible();
  expect(await identity.evaluate((node) => node.scrollWidth <= node.clientWidth)).toBe(true);
  const container = page.locator(".tracked-table-container .cds--data-table-content");
  // FR-RESPONSIVE-004 (issue #140): the narrow table stacks instead of scrolling sideways.
  expect(await container.evaluate((node) => node.scrollWidth <= node.clientWidth)).toBe(true);
  await page.getByRole("button", { name: "Options", exact: true }).click();
  await expect(page.getByRole("menuitem", { name: "View details", exact: true })).toBeVisible();
});

// Issue #168: after the one-time restart the API returns no stopped Amazon item.
test("TC-030 Amazon tab shows no stop warning after the upgrade", async ({ page, context }) => {
  const restarted = [
    { ...amazon, amazonStoppedAt: null },
    { ...amazon, id: "amazon-two", title: "Second Amazon item", amazonStoppedAt: null },
    { ...leboncoin, amazonStoppedAt: null },
  ] as FixtureItem[];
  await mockApi(context, restarted);
  const amazonTab = page.getByRole("tab", { name: "Amazon", exact: true });
  const leboncoinTab = page.getByRole("tab", { name: "LeBoncoin" });
  const amazonRow = page.getByRole("row").filter({ has: page.getByRole("button", { name: "Amazon headphones", exact: true }) });
  for (const viewport of [{ width: 1280, height: 800 }, { width: 390, height: 844 }]) {
    await page.setViewportSize(viewport);
    await page.goto("/");
    await expect(amazonTab).toHaveAttribute("aria-selected", "true");
    await expect(page.getByRole("button", { name: "Amazon headphones", exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: "Second Amazon item", exact: true })).toBeVisible();
    await expect(amazonRow).toContainText("12,99");
    await expect(page.getByText(/Amazon checks were stopped/)).toHaveCount(0);
    await expect(page.getByText(/are stopped since/)).toHaveCount(0);
  }

  await leboncoinTab.click();
  await expect(leboncoinTab).toHaveAttribute("aria-selected", "true");
  await leboncoinTab.focus();
  await page.keyboard.press("ArrowLeft");
  await expect(amazonTab).toBeFocused();
  await expect(amazonTab).toHaveAttribute("aria-selected", "true");
  await expect(page.getByRole("button", { name: "Amazon headphones", exact: true })).toBeVisible();
  await expect(page.getByText(/Amazon checks were stopped/)).toHaveCount(0);

  await page.getByRole("button", { name: "Amazon headphones", exact: true }).click();
  await expect(page).toHaveURL("/items/amazon-one");
  await expect(page.getByRole("heading", { name: "Amazon headphones", exact: true })).toBeVisible();
  await expect(page.getByText(/are stopped since/)).toHaveCount(0);
});

// Issue #275: the list shows the Amazon image the server kept, or the placeholder when it kept none.
test("TC-010 Amazon list shows the accepted image or the placeholder", async ({ page, context }) => {
  const imageUrl = "https://m.media-amazon.com/images/I/price-found.jpg";
  const withImage: FixtureItem = { ...amazon, id: "amazon-image", title: "Amazon item with image", thumbnailUrl: imageUrl };
  const withoutImage: FixtureItem = { ...amazon, id: "amazon-no-image", title: "Amazon item without image", thumbnailUrl: null };
  const api = await mockApi(context, [withImage, withoutImage, leboncoin]);
  const imageRequests: string[] = [];
  await context.route("**/*", async (route) => {
    const request = route.request();
    if (new URL(request.url()).origin === "http://127.0.0.1:4173") return route.fallback();
    if (request.url() === imageUrl) {
      imageRequests.push(request.url());
      return route.fulfill({ contentType: "image/png",
        body: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=", "base64") });
    }
    if (request.resourceType() === "image") api.unexpected.push(`image ${request.url()}`);
    return route.abort();
  });
  const rowWithImage = page.getByRole("row").filter({ has: page.getByRole("button", { name: "Amazon item with image", exact: true }) });
  const rowWithoutImage = page.getByRole("row").filter({ has: page.getByRole("button", { name: "Amazon item without image", exact: true }) });
  const expectThumbnails = async () => {
    await expect(page.getByRole("tab", { name: "Amazon", exact: true })).toHaveAttribute("aria-selected", "true");
    await expect(rowWithImage.locator("img.item-thumbnail")).toHaveAttribute("src", imageUrl);
    await expect(rowWithImage.locator(".item-thumbnail-placeholder")).toHaveCount(0);
    await expect(rowWithoutImage.locator(".item-thumbnail-placeholder")).toBeVisible();
    await expect(rowWithoutImage.locator("img.item-thumbnail")).toHaveCount(0);
  };

  await page.goto("/");
  await expectThumbnails();
  await rowWithoutImage.getByRole("button", { name: "Amazon item without image", exact: true }).click();
  await expect(page).toHaveURL("/items/amazon-no-image");
  await expect(page.getByRole("heading", { name: "Amazon item without image", exact: true })).toBeVisible();
  await expect(page.locator("img.detail-thumbnail")).toHaveCount(0);
  await page.getByRole("button", { name: "Tracked items", exact: true }).click();
  await expectThumbnails();

  await page.reload();
  await expectThumbnails();

  await page.setViewportSize({ width: 320, height: 800 });
  await page.goto("/");
  await expectThumbnails();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(320);
  await expect.poll(() => imageRequests.length, { message: "the accepted Amazon image was requested" }).toBeGreaterThan(0);
  expect(api.unexpected).toEqual([]);
});

// Issue #270: the built application served with the security headers (API_SPECIFICATION.md, "Security headers").
// The Vite dev server serves unbuilt code without headers, so these cases serve dist/ (npm run build) themselves.
test.describe("issue #270 security headers", () => {
  const policy = "default-src 'self'; script-src 'self'; style-src 'self'; font-src 'self' https://1.www.s81c.com; img-src 'self' https://img.leboncoin.fr https://m.media-amazon.com https://images-eu.ssl-images-amazon.com; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'";
  const securityHeaders = {
    "Content-Security-Policy": policy,
    "X-Frame-Options": "DENY",
    "Referrer-Policy": "no-referrer",
    "X-Content-Type-Options": "nosniff",
  };
  const fontHost = "https://1.www.s81c.com";
  const distDir = join(process.cwd(), "dist");
  const contentTypes: Record<string, string> = {
    ".html": "text/html; charset=utf-8", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml",
    ".png": "image/png", ".ico": "image/x-icon", ".woff2": "font/woff2", ".woff": "font/woff", ".json": "application/json",
  };
  const png = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=", "base64");
  const jpeg = Buffer.from("/9j/4AAQSkZJRgABAQEASABIAAD/2wBDAP//////////////////////////////////////////////////////////////////////////////////////wgALCAABAAEBAREA/8QAFBABAAAAAAAAAAAAAAAAAAAAAP/aAAgBAQABPxA=", "base64");
  const renewalsPath = "/api/v1/settings/leboncoin-session/renewals";
  const renewalId = "5f0c1a7e9b3d4c2e8a6b1d0f3c7e9a42";
  const noAiReview = { tokenConfigured: false, running: false, lastAttempt: null, latest: null, history: [], unavailableReason: null };
  const rejectedSession = {
    saved: true, hint: "9f3a", revision: 7, updatedAt: timestamp, status: "active", expiresAt: null, revokedAt: null,
    lastAttempt: { outcome: "rejected", attemptedAt: timestamp },
  };
  const noClaudeToken = { saved: false, hint: null, updatedAt: null, lastRejectedAt: null };
  const openSession = { mode: "open", user: null, version: "v20261224" };
  const userSession = { mode: "protected", user: { username: "alice", role: "user" }, version: "v20261224" };
  const adminSession = { mode: "protected", user: { username: "admin", role: "admin" }, version: "v20261224" };
  const loggedOutSession = { mode: "protected", user: null, version: "v20261224" };

  let app: Server;
  let appOrigin = "";
  let other: Server;
  let otherOrigin = "";

  function listen(server: Server) {
    return new Promise<string>((resolve) => {
      server.listen(0, "127.0.0.1", () => resolve(`http://127.0.0.1:${(server.address() as AddressInfo).port}`));
    });
  }

  // startBuiltApp serves dist/ with the four headers, and index.html for every unknown path.
  function startBuiltApp() {
    if (!existsSync(join(distDir, "index.html"))) throw new Error("dist/index.html is missing: run npm run build");
    return createServer((request, response) => {
      const pathname = decodeURIComponent(new URL(request.url ?? "/", "http://localhost").pathname);
      let file = normalize(join(distDir, pathname));
      if (!file.startsWith(distDir) || !existsSync(file) || !statSync(file).isFile()) file = join(distDir, "index.html");
      response.writeHead(200, { ...securityHeaders, "Content-Type": contentTypes[extname(file)] ?? "application/octet-stream" });
      response.end(readFileSync(file));
    });
  }

  // startOtherSite serves, on another origin, a page that embeds the application (?kind=iframe|object|embed&path=/…).
  function startOtherSite() {
    return createServer((request, response) => {
      const url = new URL(request.url ?? "/", "http://localhost");
      const target = appOrigin + (url.searchParams.get("path") ?? "/");
      const kind = url.searchParams.get("kind") ?? "iframe";
      const embed = kind === "object"
        ? `<object data="${target}" type="text/html" width="800" height="600"></object>`
        : kind === "embed"
          ? `<embed src="${target}" type="text/html" width="800" height="600">`
          : `<iframe src="${target}" width="800" height="600"></iframe>`;
      response.writeHead(200, { "Content-Type": "text/html; charset=utf-8" });
      response.end(`<!doctype html><html><body><h1>Other site</h1>${embed}</body></html>`);
    });
  }

  test.beforeAll(async () => {
    app = startBuiltApp();
    appOrigin = await listen(app);
    other = startOtherSite();
    otherOrigin = await listen(other);
  });

  test.afterAll(async () => {
    await new Promise((resolve) => app.close(resolve));
    await new Promise((resolve) => other.close(resolve));
  });

  // recordViolations collects securitypolicyviolation events in the page and policy errors in the console.
  async function recordViolations(page: Page) {
    const consoleErrors: string[] = [];
    page.on("console", (message) => {
      if (message.type() === "error" && /Content Security Policy|X-Frame-Options|frame-ancestors/i.test(message.text())) consoleErrors.push(message.text());
    });
    await page.addInitScript(() => {
      const target = window as unknown as { __violations: { directive: string; blockedURI: string }[] };
      target.__violations = [];
      document.addEventListener("securitypolicyviolation", (event) => {
        target.__violations.push({ directive: event.violatedDirective, blockedURI: event.blockedURI });
      });
    });
    return {
      consoleErrors,
      violations: () => page.evaluate(() => (window as unknown as { __violations: { directive: string; blockedURI: string }[] }).__violations),
    };
  }

  // mockBuiltApi answers the API of the built application, the IBM font CDN and the accepted image hosts.
  async function mockBuiltApi(context: BrowserContext, options: { session?: object; items?: FixtureItem[] } = {}) {
    const state = {
      session: options.session ?? openSession,
      items: structuredClone(options.items ?? [amazon, leboncoin]) as FixtureItem[],
      leboncoinSession: rejectedSession as object,
      renewalStarted: false,
      inputs: [] as { type: string; action?: string; text?: string }[][],
      frames: [] as string[],
      cancels: 0,
      imageRequests: [] as { url: string; referer: string | null }[],
      unexpected: [] as string[],
    };
    unexpectedRequests.set(context, state.unexpected);
    const plexSans = readFileSync(join(process.cwd(), "node_modules/@ibm/plex-sans/fonts/complete/woff2/IBMPlexSans-Regular.woff2"));
    await context.route(`${fontHost}/**`, (route) => route.fulfill({ contentType: "font/woff2", body: plexSans }));
    await context.route(/^https:\/\/(img\.leboncoin\.fr|m\.media-amazon\.com|images-eu\.ssl-images-amazon\.com)\//, (route) => {
      state.imageRequests.push({ url: route.request().url(), referer: route.request().headers()["referer"] ?? null });
      return route.fulfill({ contentType: "image/png", body: png });
    });
    await context.route(`${appOrigin}/api/**`, async (route) => {
      const request = route.request();
      const url = new URL(request.url());
      const method = request.method();
      const path = url.pathname;
      if (path === "/api/v1/auth/session") return route.fulfill({ json: state.session });
      if (path === "/api/v1/purchase-goals") return route.fulfill({ json: { purchaseGoals: [] } });
      if (method === "GET" && path === "/api/v1/items") return route.fulfill({ json: { items: state.items } });
      if (method === "GET" && path === "/api/v1/admin/users") return route.fulfill({ json: { users: [] } });
      if (method === "GET" && path === "/api/v1/settings/leboncoin-session") return route.fulfill({ json: { session: state.leboncoinSession } });
      if (method === "GET" && path === "/api/v1/settings/claude-token") return route.fulfill({ json: { claudeToken: noClaudeToken } });
      if (path === renewalsPath && method === "POST") {
        state.renewalStarted = true;
        return route.fulfill({ status: 202, json: { renewal: renewalObject(state, "starting") } });
      }
      if (path === `${renewalsPath}/${renewalId}` && method === "GET") return route.fulfill({ json: { renewal: renewalObject(state, "running") } });
      if (path === `${renewalsPath}/${renewalId}/frame` && method === "GET") {
        state.frames.push(url.search);
        return route.fulfill({ contentType: "image/jpeg", body: jpeg });
      }
      if (path === `${renewalsPath}/${renewalId}/input` && method === "POST") {
        state.inputs.push((request.postDataJSON() as { events: { type: string }[] }).events);
        return route.fulfill({ status: 204 });
      }
      if (path === `${renewalsPath}/${renewalId}` && method === "DELETE") {
        state.cancels += 1;
        return route.fulfill({ status: 204 });
      }
      const item = state.items.find((entry) => path === `/api/v1/items/${entry.id}`);
      if (item && method === "GET") {
        return route.fulfill({ json: { ...item, priceHistory: item.lastThreeDetections, aiReview: noAiReview,
          secondHandOffer: item.secondHandOffer && { ...item.secondHandOffer, priceHistory: item.secondHandOffer.lastThreeDetections } } });
      }
      state.unexpected.push(`${method} ${path}`);
      return route.fulfill({ status: 404, json: { error: { code: "ROUTE_NOT_FOUND", message: "Unexpected request in the test." } } });
    });
    return state;
  }

  // The renewal shows frame 1 before any input and frame 2 after it.
  function renewalObject(state: { inputs: unknown[] }, phase: string) {
    return {
      id: renewalId, state: phase, cause: null, message: null, remainingSeconds: 600,
      frame: phase === "running" ? (state.inputs.length > 0 ? 2 : 1) : 0, viewport: { width: 1024, height: 700 },
    };
  }

  function rowOf(page: Page, title: string) {
    return page.getByRole("row").filter({ has: page.getByRole("button", { name: title, exact: true }) });
  }

  async function expectImageLoaded(image: ReturnType<Page["locator"]>, src: string) {
    await expect(image).toHaveAttribute("src", src);
    await expect.poll(() => image.evaluate((node: HTMLImageElement) => node.complete && node.naturalWidth)).toBeGreaterThan(0);
  }

  test("TC-008 (#270) the built page and styles need no source the policy refuses", ({ context }) => {
    unexpectedRequests.set(context, []);
    const html = readFileSync(join(distDir, "index.html"), "utf8");
    expect(html.match(/<script\b(?![^>]*\bsrc=)[^>]*>/gi) ?? [], "inline scripts").toEqual([]);
    expect(html.match(/<style\b|\sstyle=/gi) ?? [], "inline styles").toEqual([]);
    const references = [...html.matchAll(/<(?:script|link)\b[^>]*\b(?:src|href)="([^"]+)"/gi)].map((match) => match[1]);
    expect(references.length).toBeGreaterThan(0);
    expect(references.filter((reference) => !reference.startsWith("/") || reference.startsWith("//")), "external script, style or font").toEqual([]);
    const assets = readdirSync(join(distDir, "assets")).filter((name) => name.endsWith(".css"));
    expect(assets.length).toBeGreaterThan(0);
    const fontSources = policy.split(";").map((part) => part.trim().split(/\s+/)).find(([name]) => name === "font-src")!.slice(1);
    const refused: string[] = [];
    for (const name of assets) {
      const css = readFileSync(join(distDir, "assets", name), "utf8");
      for (const match of css.matchAll(/url\(\s*(["']?)([^"')]+)\1\s*\)/g)) {
        const value = match[2];
        if (value.startsWith("data:")) refused.push(value.slice(0, 40));
        else if (/^[a-z]+:|^\/\//i.test(value) && !fontSources.includes(new URL(value, "https://placeholder.invalid").origin)) refused.push(value);
      }
    }
    expect(refused, "CSS URLs the policy refuses").toEqual([]);
  });

  test("TC-010 (#270) another site cannot show the application in a frame", async ({ page, context }) => {
    await mockBuiltApi(context);
    const recorder = await recordViolations(page);
    for (const kind of ["iframe", "object", "embed"]) {
      for (const path of ["/", "/items/amazon-one"]) {
        recorder.consoleErrors.length = 0;
        await page.goto(`${otherOrigin}/?kind=${kind}&path=${encodeURIComponent(path)}`);
        await expect(page.getByRole("heading", { name: "Other site" })).toBeVisible();
        await expect.poll(() => recorder.consoleErrors.length, { message: `${kind} ${path}: the browser reports the framing refusal` }).toBeGreaterThan(0);
        for (const frame of page.frames().filter((entry) => entry !== page.mainFrame())) {
          const text = await frame.evaluate(() => document.body?.innerText ?? "").catch(() => "");
          expect(text, `${kind} ${path}: frame content`).not.toMatch(/Tracked items|Amazon headphones|Price follower/);
        }
      }
    }
  });

  test("TC-011 (#270) every page and modal works with zero policy violations", async ({ page, context }) => {
    const api = await mockBuiltApi(context);
    const recorder = await recordViolations(page);
    await page.goto(`${appOrigin}/`);
    await expect(page.getByRole("button", { name: "Amazon headphones", exact: true })).toBeVisible();
    await page.getByRole("tab", { name: "LeBoncoin" }).click();
    await expect(page.getByRole("button", { name: "LeBoncoin bicycle", exact: true })).toBeVisible();
    await page.getByRole("button", { name: "Add item", exact: true }).first().click();
    await expect(page.getByRole("dialog").getByRole("textbox", { name: "Listing URL" })).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog")).toBeHidden();
    await rowOf(page, "LeBoncoin bicycle").getByRole("button", { name: "Options", exact: true }).click();
    await page.getByRole("menuitem", { name: "Delete", exact: true }).click();
    await expect(page.getByRole("dialog").getByRole("button", { name: "Delete", exact: true })).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog")).toBeHidden();
    for (const [id, title] of [["amazon-one", "Amazon headphones"], ["leboncoin-one", "LeBoncoin bicycle"]]) {
      await page.goto(`${appOrigin}/items/${id}`);
      await expect(page.getByRole("heading", { name: title, exact: true })).toBeVisible();
      await expect(page.getByRole("heading", { name: "AI review", exact: true })).toBeVisible();
    }
    const menu = page.getByRole("button", { name: "Application menu", exact: true });
    await menu.click();
    await page.getByRole("menuitem", { name: "Settings", exact: true }).click();
    await expect(page.getByRole("dialog", { name: "Settings" }).getByRole("textbox", { name: "LeBonCoin session" })).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog", { name: "Settings" })).toBeHidden();
    await menu.click();
    await page.getByRole("menuitem", { name: "Information", exact: true }).click();
    await expect(page.getByRole("dialog", { name: "Information" })).toContainText("v20261224");
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog", { name: "Information" })).toBeHidden();
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto(`${appOrigin}/`);
    await expect(page.getByRole("button", { name: "Amazon headphones", exact: true })).toBeVisible();
    await page.getByRole("button", { name: "Application menu", exact: true }).focus();
    await page.keyboard.press("Enter");
    await expect(page.getByRole("menuitem", { name: "Information", exact: true })).toBeVisible();
    await page.keyboard.press("Escape");
    expect(await recorder.violations(), "open mode violations").toEqual([]);

    await page.setViewportSize({ width: 1280, height: 800 });
    for (const [session, heading] of [[loggedOutSession, "Log in to Price follower"], [adminSession, "Users"], [userSession, "Tracked items"]] as const) {
      api.session = session;
      await page.goto(`${appOrigin}/`);
      await expect(page.getByRole("heading", { name: heading, exact: true })).toBeVisible();
      expect(await recorder.violations(), `${heading} violations`).toEqual([]);
    }
    expect(recorder.consoleErrors).toEqual([]);
  });

  test("TC-012 (#270) Carbon styles and IBM Plex fonts load under the policy", async ({ page, context }) => {
    await mockBuiltApi(context);
    const recorder = await recordViolations(page);
    await page.goto(`${appOrigin}/`);
    const button = page.getByRole("button", { name: "Add item", exact: true }).first();
    await expect(button).toBeVisible();
    expect(await button.evaluate((node) => getComputedStyle(node).backgroundColor)).toBe("rgb(15, 98, 254)");
    expect(await page.evaluate(() => getComputedStyle(document.body).fontFamily)).toMatch(/^"?IBM Plex Sans"?/);
    await expect.poll(() => page.evaluate(async () => {
      await document.fonts.ready;
      return [...document.fonts].some((face) => face.family.replace(/"/g, "") === "IBM Plex Sans" && face.status === "loaded");
    }), { message: "an IBM Plex Sans face is loaded" }).toBe(true);
    expect(await recorder.violations()).toEqual([]);
    expect(recorder.consoleErrors).toEqual([]);
  });

  const lbcImage = "https://img.leboncoin.fr/a.jpg";
  const amazonImage = "https://m.media-amazon.com/b.jpg";
  const amazonEuImage = "https://images-eu.ssl-images-amazon.com/c.jpg";
  const imageItems: FixtureItem[] = [
    { ...amazon, thumbnailUrl: amazonImage },
    { ...amazon, id: "amazon-eu", title: "Amazon EU item", thumbnailUrl: amazonEuImage },
    { ...leboncoin, thumbnailUrl: lbcImage },
  ];

  test("TC-013 (#270) accepted thumbnails load without a Referer", async ({ page, context }) => {
    const api = await mockBuiltApi(context, { items: imageItems });
    const recorder = await recordViolations(page);
    await page.goto(`${appOrigin}/`);
    await expectImageLoaded(rowOf(page, "Amazon headphones").locator("img.item-thumbnail"), amazonImage);
    await expectImageLoaded(rowOf(page, "Amazon EU item").locator("img.item-thumbnail"), amazonEuImage);
    await page.getByRole("tab", { name: "LeBoncoin" }).click();
    await expectImageLoaded(rowOf(page, "LeBoncoin bicycle").locator("img.item-thumbnail"), lbcImage);
    for (const [id, src] of [["amazon-one", amazonImage], ["amazon-eu", amazonEuImage], ["leboncoin-one", lbcImage]]) {
      await page.goto(`${appOrigin}/items/${id}`);
      await expectImageLoaded(page.locator("img.detail-thumbnail"), src);
    }
    expect(new Set(api.imageRequests.map((entry) => entry.url))).toEqual(new Set([amazonImage, amazonEuImage, lbcImage]));
    expect(api.imageRequests.filter((entry) => entry.referer !== null), "image requests with a Referer").toEqual([]);
    expect(await recorder.violations()).toEqual([]);
  });

  test("TC-014 (#270) the listing link opens the listing without a Referer", async ({ page, context }) => {
    await mockBuiltApi(context, { items: imageItems });
    const listingRequests: { url: string; referer: string | null }[] = [];
    await context.route("https://www.leboncoin.fr/**", (route) => {
      listingRequests.push({ url: route.request().url(), referer: route.request().headers()["referer"] ?? null });
      return route.fulfill({ contentType: "text/html", body: "<!doctype html><title>Listing</title>" });
    });
    await page.goto(`${appOrigin}/items/leboncoin-one`);
    const opened = context.waitForEvent("page");
    await page.getByRole("link", { name: "Open on LeBoncoin" }).click();
    const listing = await opened;
    await listing.waitForLoadState();
    expect(listing.url()).toBe(leboncoin.url);
    expect(listingRequests).toEqual([{ url: leboncoin.url, referer: null }]);
  });

  test("TC-015 (#270) an Amazon thumbnail on another host is refused and the item still shows", async ({ page, context }) => {
    const oldImage = "http://example.com/old.jpg";
    const api = await mockBuiltApi(context, { items: [{ ...amazon, thumbnailUrl: oldImage }, leboncoin] });
    const refusedHostRequests: string[] = [];
    await context.route("http://example.com/**", (route) => {
      refusedHostRequests.push(route.request().url());
      return route.fulfill({ contentType: "image/png", body: png });
    });
    const recorder = await recordViolations(page);
    await page.goto(`${appOrigin}/`);
    const row = rowOf(page, "Amazon headphones");
    await expect(row).toContainText("12,99");
    await expect(row.getByRole("button", { name: "Options", exact: true })).toBeVisible();
    await page.goto(`${appOrigin}/items/amazon-one`);
    await expect(page.getByRole("heading", { name: "Amazon headphones", exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: "Refresh price" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Open on Amazon" })).toBeVisible();
    await expect(page.locator(".detail-page")).toContainText("12,99");
    expect(refusedHostRequests, "requests that reached example.com").toEqual([]);
    const violations = await recorder.violations();
    expect(violations.length, "the browser refused the image").toBeGreaterThan(0);
    expect(violations.filter((entry) => !(entry.directive.startsWith("img-src") && entry.blockedURI.startsWith("http://example.com"))), "other violations").toEqual([]);
    expect(api.unexpected).toEqual([]);
  });

  test("TC-016 (#270) the session renewal view shows frames and relays input under the policy", async ({ page, context }) => {
    const api = await mockBuiltApi(context);
    const recorder = await recordViolations(page);
    await page.goto(`${appOrigin}/`);
    await page.getByRole("button", { name: "Application menu", exact: true }).click();
    await page.getByRole("menuitem", { name: "Settings", exact: true }).click();
    await page.getByTestId("renewal-start").click();
    const frame = page.getByTestId("renewal-frame");
    await expect(frame).toHaveAttribute("src", `${renewalsPath}/${renewalId}/frame?n=1`);
    await expect.poll(() => frame.evaluate((node: HTMLImageElement) => node.complete && node.naturalWidth)).toBeGreaterThan(0);
    const surface = page.getByTestId("renewal-surface");
    const box = (await surface.boundingBox())!;
    await surface.click({ position: { x: 20, y: 20 } });
    await page.mouse.move(box.x + 30, box.y + 30);
    await page.mouse.down();
    await page.mouse.move(box.x + 120, box.y + 90, { steps: 5 });
    await page.mouse.up();
    await surface.focus();
    await page.keyboard.type("abc");
    await expect(frame).toHaveAttribute("src", `${renewalsPath}/${renewalId}/frame?n=2`);
    await expect.poll(() => api.frames).toContain("?n=2");
    await expect.poll(() => {
      const events = api.inputs.flat();
      return {
        down: events.some((event) => event.action === "down"),
        move: events.some((event) => event.action === "move"),
        up: events.some((event) => event.action === "up"),
        text: events.filter((event) => event.type === "text").map((event) => event.text).join(""),
      };
    }).toEqual({ down: true, move: true, up: true, text: "abc" });
    await page.getByRole("button", { name: /^Cancel renewal/ }).click();
    await expect.poll(() => api.cancels).toBeGreaterThan(0);
    expect(await recorder.violations()).toEqual([]);
    expect(recorder.consoleErrors).toEqual([]);
  });
});
