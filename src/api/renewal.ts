import { request } from "./client";

// LeBoncoin session renewal with a browser running on the server (issue #419, API_SPECIFICATION.md).
const renewalsPath = "/api/v1/settings/leboncoin-session/renewals";

export type RenewalState = "starting" | "running" | "renewed" | "cancelled" | "failed";
export type RenewalCause = "browser_start" | "unreachable" | "browser_lost" | "time_limit" | "save_failed" | "started_elsewhere";

export interface Viewport {
  width: number;
  height: number;
}

export interface Renewal {
  id: string;
  state: RenewalState;
  cause: RenewalCause | null;
  message: string | null;
  remainingSeconds: number;
  frame: number;
  viewport: Viewport;
}

export type RenewalInput =
  | { type: "mouse"; action: "down" | "up" | "move"; x: number; y: number }
  | { type: "mouse"; action: "wheel"; x: number; y: number; deltaX: number; deltaY: number }
  | { type: "key"; key: string }
  | { type: "text"; text: string };

export async function startRenewal(viewport: Viewport): Promise<Renewal> {
  const response = await request<{ renewal: Renewal }>(renewalsPath, { method: "POST", body: JSON.stringify({ viewport }) });
  return response.renewal;
}

export async function getRenewal(id: string): Promise<Renewal> {
  const response = await request<{ renewal: Renewal }>(`${renewalsPath}/${id}`);
  return response.renewal;
}

// The frame number in the URL makes the image change when a new frame exists; the server ignores it.
export function renewalFrameUrl(id: string, frame: number): string {
  return `${renewalsPath}/${id}/frame?n=${frame}`;
}

export function sendRenewalInput(id: string, events: RenewalInput[]): Promise<void> {
  return request<void>(`${renewalsPath}/${id}/input`, { method: "POST", body: JSON.stringify({ events }) });
}

// keepalive lets the request finish while the page is being left.
export function cancelRenewal(id: string, options?: { keepalive?: boolean }): Promise<void> {
  return request<void>(`${renewalsPath}/${id}`, { method: "DELETE", keepalive: options?.keepalive });
}
