import { useEffect, useRef, useState, type PointerEvent as ReactPointerEvent } from "react";
import { Button, InlineLoading, InlineNotification } from "@carbon/react";
import { ApiError } from "../api/client";
import {
  cancelRenewal,
  getRenewal,
  renewalFrameUrl,
  sendRenewalInput,
  startRenewal,
  type Renewal,
  type RenewalInput,
  type Viewport,
} from "../api/renewal";

// Renewal of the LeBoncoin session with a browser running on the server (issue #419, FR-LBC-REN-*).

interface Props {
  onRenewed: () => void;
  onActiveChange: (active: boolean) => void;
}

type Phase = "idle" | "starting" | "running" | "failed" | "startError";

const pollInterval = 500;
const connectionLostAfter = 10_000;
const moveInterval = 40;
const maxBatch = 64;
const maxDelta = 2000;
const maxText = 256;
const scrollStep = 300;
// The keys relayed to the page (API allow-list); Tab and Escape keep their meaning here.
const relayedKeys = new Set(["Enter", "Backspace", "Delete", "ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown", "Home", "End", "PageUp", "PageDown"]);
const lostMessage = "The connection with the server was lost. Try again, or paste a session in Settings.";
const endedMessage = "The renewal ended. Start a renewal again, or paste a session in Settings.";

const clamp = (value: number, min: number, max: number) => Math.min(max, Math.max(min, value));

function timeLeft(seconds: number) {
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
}

function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : "The server could not be reached.";
}

// Text the page accepts as typed: no control characters, at most maxText characters.
function typedText(text: string) {
  return [...text.replace(/\p{Cc}/gu, "")].slice(0, maxText).join("");
}

export default function SessionRenewal({ onRenewed, onActiveChange }: Props) {
  const [phase, setPhase] = useState<Phase>("idle");
  const [renewal, setRenewal] = useState<Renewal | null>(null);
  const [message, setMessage] = useState("");
  const rootRef = useRef<HTMLDivElement>(null);
  const surfaceRef = useRef<HTMLDivElement>(null);
  const startButtonRef = useRef<HTMLButtonElement>(null);
  const cancelButtonRef = useRef<HTMLButtonElement>(null);
  // The id of the starting or running renewal; null once it ended.
  const activeId = useRef<string | null>(null);
  // Incremented by every cancel, so a start answered after it is cancelled at once.
  const attempt = useRef(0);
  const viewport = useRef<Viewport>({ width: 1024, height: 700 });
  const queue = useRef<RenewalInput[]>([]);
  const sending = useRef(false);
  const inputStopped = useRef(false);
  const pointer = useRef({ down: false, lastMove: 0, pending: null as { x: number; y: number } | null, last: { x: 0, y: 0 } });
  const onRenewedRef = useRef(onRenewed);
  onRenewedRef.current = onRenewed;

  const active = phase === "starting" || phase === "running";
  const renewalId = active ? renewal?.id ?? null : null;

  useEffect(() => { onActiveChange(active); }, [active, onActiveChange]);

  // Focus follows the action: Cancel while a renewal is active, Renew session once it ended.
  const wasActive = useRef(false);
  useEffect(() => {
    if (active) cancelButtonRef.current?.focus();
    else if (wasActive.current) startButtonRef.current?.focus();
    wasActive.current = active;
  }, [active]);

  // Leaving the page or closing Settings ends the renewal (FR-LBC-REN-009).
  useEffect(() => {
    const leave = () => {
      const id = activeId.current;
      activeId.current = null;
      attempt.current += 1;
      if (id) cancelRenewal(id, { keepalive: true }).catch(() => undefined);
    };
    window.addEventListener("pagehide", leave);
    return () => {
      window.removeEventListener("pagehide", leave);
      leave();
    };
  }, []);

  function end(next: Phase, text = "") {
    activeId.current = null;
    queue.current = [];
    setPhase(next);
    setMessage(text);
  }

  // Polling is the heartbeat; one request at a time (TS-LBC-REN-006).
  useEffect(() => {
    if (!renewalId) return;
    let stopped = false;
    let timer: ReturnType<typeof setTimeout>;
    let failingSince: number | null = null;
    const poll = async () => {
      try {
        const next = await getRenewal(renewalId);
        if (stopped) return;
        failingSince = null;
        setRenewal(next);
        if (next.state === "running") setPhase("running");
        else if (next.state === "renewed") {
          end("idle");
          onRenewedRef.current();
          return;
        } else if (next.state === "cancelled") {
          end("idle");
          return;
        } else if (next.state === "failed") {
          end("failed", next.message ?? endedMessage);
          return;
        }
      } catch (error) {
        if (stopped) return;
        if (error instanceof ApiError && error.code === "RENEWAL_NOT_FOUND") {
          end("failed", endedMessage);
          return;
        }
        failingSince ??= Date.now();
        if (Date.now() - failingSince >= connectionLostAfter) {
          end("failed", lostMessage);
          return;
        }
      }
      timer = setTimeout(() => void poll(), pollInterval);
    };
    timer = setTimeout(() => void poll(), pollInterval);
    return () => {
      stopped = true;
      clearTimeout(timer);
    };
  }, [renewalId]);

  async function start() {
    const width = clamp(Math.floor(rootRef.current?.clientWidth ?? 1024), 320, 1280);
    const height = clamp(Math.round(window.innerHeight * 0.6), 360, 700);
    const current = attempt.current;
    setPhase("starting");
    setMessage("");
    setRenewal(null);
    try {
      const started = await startRenewal({ width, height });
      if (attempt.current !== current) {
        cancelRenewal(started.id, { keepalive: true }).catch(() => undefined);
        return;
      }
      activeId.current = started.id;
      viewport.current = started.viewport;
      queue.current = [];
      inputStopped.current = false;
      setRenewal(started);
    } catch (error) {
      if (attempt.current === current) end("startError", errorMessage(error));
    }
  }

  function cancel() {
    const id = activeId.current;
    attempt.current += 1;
    end("idle");
    if (id) cancelRenewal(id, { keepalive: true }).catch(() => undefined);
  }

  // Input events leave in order, in batches, one request at a time.
  function enqueue(event: RenewalInput) {
    if (!activeId.current || inputStopped.current) return;
    queue.current.push(event);
    if (!sending.current) setTimeout(() => void flush(), 0);
  }

  async function flush() {
    const id = activeId.current;
    if (sending.current || !id || queue.current.length === 0) return;
    sending.current = true;
    const batch = queue.current.splice(0, maxBatch);
    try {
      await sendRenewalInput(id, batch);
    } catch (error) {
      // A renewal that is no longer running takes no more input; the poll shows its final state.
      if (error instanceof ApiError && error.code === "RENEWAL_NOT_RUNNING") {
        inputStopped.current = true;
        queue.current = [];
      }
    } finally {
      sending.current = false;
    }
    if (queue.current.length > 0) void flush();
  }

  // The pointer position in the server browser's page.
  function pagePoint(clientX: number, clientY: number) {
    const rect = surfaceRef.current!.getBoundingClientRect();
    const { width, height } = viewport.current;
    return {
      x: clamp(Math.round(((clientX - rect.left) * width) / (rect.width || 1)), 0, width),
      y: clamp(Math.round(((clientY - rect.top) * height) / (rect.height || 1)), 0, height),
    };
  }

  function pointerDown(event: ReactPointerEvent<HTMLDivElement>) {
    if (event.button !== 0) return;
    event.preventDefault();
    event.currentTarget.setPointerCapture(event.pointerId);
    event.currentTarget.focus();
    const point = pagePoint(event.clientX, event.clientY);
    pointer.current = { down: true, lastMove: performance.now(), pending: null, last: point };
    enqueue({ type: "mouse", action: "down", ...point });
  }

  function pointerMove(event: ReactPointerEvent<HTMLDivElement>) {
    const state = pointer.current;
    if (!state.down) return;
    const point = pagePoint(event.clientX, event.clientY);
    state.last = point;
    const now = performance.now();
    if (now - state.lastMove >= moveInterval) {
      state.lastMove = now;
      state.pending = null;
      enqueue({ type: "mouse", action: "move", ...point });
    } else {
      state.pending = point;
    }
  }

  function pointerUp(event: ReactPointerEvent<HTMLDivElement>, cancelled = false) {
    const state = pointer.current;
    if (!state.down) return;
    const point = cancelled ? state.last : pagePoint(event.clientX, event.clientY);
    if (state.pending) enqueue({ type: "mouse", action: "move", ...state.pending });
    pointer.current = { down: false, lastMove: 0, pending: null, last: point };
    enqueue({ type: "mouse", action: "up", ...point });
  }

  function scroll(deltaY: number) {
    const { width, height } = viewport.current;
    enqueue({ type: "mouse", action: "wheel", x: Math.round(width / 2), y: Math.round(height / 2), deltaX: 0, deltaY });
  }

  // Wheel, typed text and keys need native listeners: wheel must not be passive, and beforeinput
  // carries the typed text (also from a phone keyboard).
  const running = phase === "running";
  useEffect(() => {
    const surface = surfaceRef.current;
    if (!running || !surface) return;
    const wheel = (event: WheelEvent) => {
      event.preventDefault();
      const deltaX = clamp(Math.round(event.deltaX), -maxDelta, maxDelta);
      const deltaY = clamp(Math.round(event.deltaY), -maxDelta, maxDelta);
      if (deltaX === 0 && deltaY === 0) return;
      enqueue({ type: "mouse", action: "wheel", ...pagePoint(event.clientX, event.clientY), deltaX, deltaY });
    };
    const keydown = (event: KeyboardEvent) => {
      if (event.ctrlKey || event.metaKey || event.altKey || !relayedKeys.has(event.key)) return;
      event.preventDefault();
      enqueue({ type: "key", key: event.key });
    };
    const beforeinput = (event: InputEvent) => {
      if (event.inputType === "insertCompositionText") return;
      event.preventDefault();
      const text = event.inputType === "insertText" && event.data ? typedText(event.data) : "";
      if (text) enqueue({ type: "text", text });
    };
    const compositionend = (event: CompositionEvent) => {
      const text = typedText(event.data ?? "");
      surface.textContent = "";
      if (text) enqueue({ type: "text", text });
    };
    surface.addEventListener("wheel", wheel, { passive: false });
    surface.addEventListener("keydown", keydown);
    surface.addEventListener("beforeinput", beforeinput);
    surface.addEventListener("compositionend", compositionend);
    return () => {
      surface.removeEventListener("wheel", wheel);
      surface.removeEventListener("keydown", keydown);
      surface.removeEventListener("beforeinput", beforeinput);
      surface.removeEventListener("compositionend", compositionend);
    };
  }, [running]); // the handlers read refs only

  const view = renewal ?? { frame: 0, remainingSeconds: 0, viewport: viewport.current, id: "" };

  return (
    <div className="session-renewal" ref={rootRef}>
      {phase === "failed" && (
        <InlineNotification kind="error" role="alert" title="Renewal stopped" subtitle={message} lowContrast hideCloseButton className="modal-notification" />
      )}
      {phase === "startError" && (
        <InlineNotification kind="error" role="alert" title="Could not start the renewal" subtitle={message} lowContrast hideCloseButton className="modal-notification" />
      )}
      {!active && (
        <>
          <Button kind="tertiary" size="sm" ref={startButtonRef} data-testid="renewal-start" onClick={() => void start()}>
            Renew session<span className="cds--visually-hidden"> for the LeBoncoin session</span>
          </Button>
          <p className="session-renewal-help">
            Opens LeBoncoin in a browser running on the server, where you complete any verification. The new session is saved automatically.
          </p>
        </>
      )}
      {phase === "starting" && (
        <div role="status">
          <InlineLoading description="Starting the server browser…" />
        </div>
      )}
      {running && (
        <>
          <p className="session-renewal-help">
            Complete any verification LeBoncoin shows below. The session is saved automatically when LeBoncoin accepts it. Tab leaves the view.
          </p>
          <p className="session-renewal-time" data-testid="renewal-time-left">Time left: {timeLeft(view.remainingSeconds)}</p>
          <section className="session-renewal-view" aria-label="LeBoncoin page from the server browser" data-testid="renewal-view">
            <div className="session-renewal-screen" style={{ aspectRatio: `${view.viewport.width} / ${view.viewport.height}` }}>
              {view.frame > 0 && (
                <img data-testid="renewal-frame" src={renewalFrameUrl(view.id, view.frame)} alt="Current LeBoncoin page" draggable={false} />
              )}
              <div
                ref={surfaceRef}
                className="session-renewal-surface"
                data-testid="renewal-surface"
                tabIndex={0}
                role="group"
                aria-label="LeBoncoin page. Click, drag and type here. Press Tab to leave."
                contentEditable="plaintext-only"
                suppressContentEditableWarning
                inputMode="text"
                onPointerDown={pointerDown}
                onPointerMove={pointerMove}
                onPointerUp={(event) => pointerUp(event)}
                onPointerCancel={(event) => pointerUp(event, true)}
              />
            </div>
            <div className="session-renewal-actions">
              <Button kind="ghost" size="sm" onClick={() => scroll(-scrollStep)}>Scroll up</Button>
              <Button kind="ghost" size="sm" onClick={() => scroll(scrollStep)}>Scroll down</Button>
            </div>
          </section>
        </>
      )}
      {active && (
        <Button kind="secondary" size="sm" ref={cancelButtonRef} onClick={cancel}>
          Cancel<span className="cds--visually-hidden"> renewal of the LeBoncoin session</span>
        </Button>
      )}
    </div>
  );
}
