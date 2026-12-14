(() => {
  "use strict";
  const region = document.querySelector("[data-kinpage-comments]");
  if (!region || !globalThis.kinpageNostrVerify || !globalThis.crypto?.subtle) return;

  const config = JSON.parse(region.querySelector("[data-comment-config]").textContent);
  const list = region.querySelector("[data-comments]");
  const form = region.querySelector("form");
  const content = form.querySelector("textarea");
  const submit = form.querySelector("[type=submit]");
  const replyLabel = form.querySelector("[data-reply-label]");
  const clearReply = form.querySelector("[data-clear-reply]");
  const status = region.querySelector("[data-comment-status]");
  const connection = region.querySelector("[data-relay-status]");
  const alternate = region.querySelector("[data-comment-alternate]");
  if (alternate?.querySelector("a").href.split("#")[0] === location.origin + location.pathname) alternate.hidden = true;
  const events = new Map();
  const hidden = new Set(config.hidden || []);
  const encoder = new TextEncoder();
  const pubkeyPattern = /^[0-9a-f]{64}$/;
  const signaturePattern = /^[0-9a-f]{128}$/;
  let socket;
  let reconnect;
  let backoff = 2500;
  let stopped = false;
  let parentID = "";
  let pending = null;
  let awaiting = false;
  let acknowledgement;

  const tag = (event, name) => event.tags.find((item) => item[0] === name)?.[1] || "";
  const hex = (value) => Uint8Array.from(value.match(/../g), (item) => Number.parseInt(item, 16));
  const topic = config.topic;

  async function valid(event) {
    if (!event || event.kind !== 1111 || !pubkeyPattern.test(event.id) || !pubkeyPattern.test(event.pubkey) ||
        !signaturePattern.test(event.sig) || !Number.isSafeInteger(event.created_at) || event.created_at <= 0 ||
        typeof event.content !== "string" || !event.content.trim() || encoder.encode(event.content).length > 8000 ||
        !Array.isArray(event.tags) || event.tags.length > 32 ||
        !event.tags.every((item) => Array.isArray(item) && item.length > 0 && item.length <= 6 &&
          item.every((value) => typeof value === "string" && encoder.encode(value).length <= 1024))) return false;
    if (tag(event, "I") !== topic || tag(event, "K") !== "web") return false;
    const reply = tag(event, "k") === "1111";
    if (reply) {
      if (!pubkeyPattern.test(tag(event, "e")) || !pubkeyPattern.test(tag(event, "p")) || tag(event, "i")) return false;
    } else if (tag(event, "k") !== "web" || tag(event, "i") !== topic || tag(event, "e")) {
      return false;
    }
    const hashed = new Uint8Array(await crypto.subtle.digest("SHA-256", encoder.encode(
      JSON.stringify([0, event.pubkey, event.created_at, event.kind, event.tags, event.content]),
    )));
    if (Array.from(hashed, (byte) => byte.toString(16).padStart(2, "0")).join("") !== event.id) return false;
    return globalThis.kinpageNostrVerify(hex(event.sig), hashed, hex(event.pubkey));
  }

  function render() {
    const children = new Map();
    const ordered = [...events.values()].sort((a, b) => a.created_at - b.created_at || a.id.localeCompare(b.id));
    for (const event of ordered) {
      const parent = tag(event, "e");
      if (parent && events.get(parent)?.pubkey !== tag(event, "p")) continue;
      if (!children.has(parent)) children.set(parent, []);
      children.get(parent).push(event);
    }
    function add(target, parent, depth) {
      for (const event of children.get(parent) || []) {
        const row = document.createElement("li");
        row.dataset.eventId = event.id;
        const author = document.createElement("span");
        author.textContent = event.pubkey.slice(0, 12);
        author.title = event.pubkey;
        const date = document.createElement("time");
        const timestamp = new Date(event.created_at * 1000);
        if (Number.isFinite(timestamp.getTime())) {
          date.dateTime = timestamp.toISOString();
          date.textContent = timestamp.toLocaleString();
        }
        const text = document.createElement("p");
        text.textContent = event.content;
        const button = document.createElement("button");
        button.type = "button";
        button.textContent = "Reply";
        button.dataset.reply = event.id;
        row.append(author, date, text, button);
        if (depth < 8 && children.has(event.id)) {
          const replies = document.createElement("ol");
          add(replies, event.id, depth + 1);
          row.append(replies);
        }
        target.append(row);
      }
    }
    const fragment = document.createDocumentFragment();
    add(fragment, "", 0);
    list.replaceChildren(fragment);
    region.querySelector("[data-no-comments]").hidden = list.childElementCount !== 0;
  }

  async function receive(event) {
    if (hidden.has(event?.id) || events.has(event?.id) || events.size >= 500 || !await valid(event)) return;
    events.set(event.id, event);
    render();
  }

  function resetReply() {
    parentID = "";
    replyLabel.textContent = "";
    clearReply.hidden = true;
  }

  list.addEventListener("click", (event) => {
    const chosen = event.target.closest("[data-reply]")?.dataset.reply;
    const item = events.get(chosen);
    if (!item || pending || awaiting) return;
    parentID = chosen;
    replyLabel.textContent = `Replying to ${item.pubkey.slice(0, 12)}`;
    clearReply.hidden = false;
    content.focus();
  });
  clearReply.addEventListener("click", () => {
    if (!pending && !awaiting) resetReply();
  });

  function updateForm() {
    submit.disabled = awaiting || socket?.readyState !== WebSocket.OPEN;
    content.readOnly = awaiting || Boolean(pending);
    form.querySelector("[data-discard]").hidden = !pending || awaiting;
    submit.textContent = pending && !awaiting ? "Retry sending" : "Sign and send";
    if (alternate && typeof window.nostr?.signEvent === "function") alternate.hidden = true;
  }

  function retryable(message) {
    clearTimeout(acknowledgement);
    awaiting = false;
    status.textContent = message;
    updateForm();
  }

  form.querySelector("[data-discard]").addEventListener("click", () => {
    pending = null;
    status.textContent = "";
    updateForm();
  });

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (awaiting || socket?.readyState !== WebSocket.OPEN) return;
    awaiting = true;
    updateForm();
    try {
      if (!pending) {
        const signer = window.nostr;
        if (typeof signer?.signEvent !== "function") {
          retryable("A Nostr browser signer is required to send a comment.");
          return;
        }
        const text = content.value.trim();
        if (!text || encoder.encode(text).length > 8000) {
          retryable("Enter a comment of up to 8,000 bytes.");
          return;
        }
        const parent = events.get(parentID);
        const tags = [["I", topic], ["K", "web"]];
        if (parent) tags.push(["e", parent.id, config.relay, parent.pubkey], ["k", "1111"], ["p", parent.pubkey]);
        else tags.push(["i", topic], ["k", "web"]);
        const draft = { kind: 1111, created_at: Math.floor(Date.now() / 1000), content: text, tags };
        const signed = await signer.signEvent(draft);
        if (!await valid(signed) || signed.content !== text || JSON.stringify(signed.tags) !== JSON.stringify(tags)) {
          retryable("The signature returned by the signer was invalid.");
          return;
        }
        pending = signed;
      }
      if (socket?.readyState !== WebSocket.OPEN) {
        retryable("Relay disconnected. The signed comment can be retried.");
        return;
      }
      socket.send(JSON.stringify(["EVENT", pending]));
      status.textContent = "Waiting for relay acknowledgement…";
      acknowledgement = setTimeout(() => retryable("No relay acknowledgement. Retry the same signed comment."), 10000);
    } catch {
      retryable(pending ? "Could not send the signed comment. Retry when connected." : "Signing was cancelled or failed.");
    }
  });

  function connect() {
    if (stopped) return;
    connection.textContent = "Connecting to the relay…";
    const current = new WebSocket(config.relay);
    socket = current;
    current.addEventListener("open", () => {
      if (stopped || current !== socket) return;
      backoff = 2500;
      connection.textContent = "Relay connected";
      current.send(JSON.stringify(["REQ", "comments", { kinds: [1111], "#I": [topic], limit: 200 }]));
      updateForm();
    });
    current.addEventListener("message", (message) => {
      if (current !== socket || typeof message.data !== "string" || message.data.length > 60000) return;
      let frame;
      try { frame = JSON.parse(message.data); } catch { return; }
      if (!Array.isArray(frame)) return;
      if (frame[0] === "EVENT" && frame[1] === "comments") {
        receive(frame[2]).catch(() => {});
      } else if (frame[0] === "OK" && pending && frame[1] === pending.id) {
        if (frame[2] === true) {
          receive(pending).catch(() => {});
          pending = null;
          content.value = "";
          resetReply();
          retryable("Comment delivered to the relay.");
        } else {
          retryable("The relay declined this comment.");
        }
      } else if (frame[0] === "CLOSED" && frame[1] === "comments") {
        connection.textContent = "The relay did not allow this subscription.";
      }
    });
    current.addEventListener("close", () => {
      if (stopped || current !== socket) return;
      connection.textContent = "Relay offline. Archived comments are still available.";
      if (pending) retryable("Relay disconnected. The signed comment can be retried.");
      else updateForm();
      reconnect = setTimeout(connect, backoff);
      backoff = Math.min(30000, backoff * 2);
    });
  }

  form.hidden = false;
  updateForm();
  Promise.all((config.archive || []).map((event) => receive(event).catch(() => {}))).catch(() => {});
  connect();
  window.addEventListener("pagehide", () => {
    stopped = true;
    clearTimeout(reconnect);
    clearTimeout(acknowledgement);
    if (socket?.readyState === WebSocket.OPEN) socket.send(JSON.stringify(["CLOSE", "comments"]));
    socket?.close();
  });
  window.addEventListener("pageshow", (event) => {
    if (!event.persisted) return;
    stopped = false;
    if (pending) retryable("Reconnect before retrying the signed comment.");
    connect();
  });
})();
