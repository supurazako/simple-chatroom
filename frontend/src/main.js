import "./styles.css";

const joinPanel = document.getElementById("join-panel");
const chatPanel = document.getElementById("chat-panel");
const joinForm = document.getElementById("join-form");
const chatForm = document.getElementById("chat-form");
const nameInput = document.getElementById("name-input");
const messageInput = document.getElementById("message-input");
const joinError = document.getElementById("join-error");
const messageList = document.getElementById("message-list");
const sendButton = document.getElementById("send-button");
const connectionStatus = document.getElementById("connection-status");
const jumpToBottomButton = document.getElementById("jump-to-bottom");
const jumpToBottomBadge = document.getElementById("jump-to-bottom-badge");
const jumpToBottomLabel = document.getElementById("jump-to-bottom-label");
const defaultComposerHeight = messageInput ? messageInput.scrollHeight : 0;
const pageBody = document.body;
const autoScrollThreshold = 48;

let socket;
let currentName = "";
let unreadCount = 0;

joinForm.addEventListener("submit", (event) => {
  event.preventDefault();

  const name = nameInput.value.trim();
  if (!name) {
    joinError.textContent = "Name is required.";
    return;
  }

  connect(name);
});

chatForm.addEventListener("submit", (event) => {
  event.preventDefault();
  sendCurrentMessage();
});

messageInput.addEventListener("keydown", (event) => {
  if (event.key !== "Enter" || (!event.ctrlKey && !event.metaKey)) {
    return;
  }

  event.preventDefault();
  sendCurrentMessage();
});

messageInput.addEventListener("input", () => {
  autoresizeComposer();
});

messageList.addEventListener("scroll", () => {
  if (isNearBottom()) {
    resetJumpToBottom();
    return;
  }

  updateJumpToBottomButton();
});

jumpToBottomButton.addEventListener("click", () => {
  scrollMessagesToBottom(true);
  resetJumpToBottom();
});

function connect(name) {
  joinError.textContent = "";
  setStatus("Connecting", false);

  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  const url = `${protocol}//${window.location.host}/ws?name=${encodeURIComponent(name)}`;
  const nextSocket = new WebSocket(url);

  nextSocket.addEventListener("open", () => {
    socket = nextSocket;
    currentName = name;
    pageBody.classList.add("chat-active");
    joinPanel.classList.add("hidden");
    chatPanel.classList.remove("hidden");
    messageList.innerHTML = "";
    resetJumpToBottom();
    messageInput.disabled = false;
    sendButton.disabled = false;
    autoresizeComposer(true);
    setStatus("Online", true);
    scrollMessagesToBottom();
    messageInput.focus();
  });

  nextSocket.addEventListener("message", (event) => {
    const payload = JSON.parse(event.data);
    appendMessage(payload);
  });

  nextSocket.addEventListener("close", () => {
    setStatus("Offline", false);
    if (socket === nextSocket) {
      appendMessage({
        type: "system",
        text: "Connection closed. Refresh to join again.",
        sent_at: new Date().toISOString(),
      });
      sendButton.disabled = true;
      messageInput.disabled = true;
    }
  });

  nextSocket.addEventListener("error", () => {
    if (!currentName) {
      joinError.textContent = "Could not connect to the server.";
      setStatus("Offline", false);
    }
  });
}

function sendCurrentMessage() {
  const text = messageInput.value.trim();
  if (!socket || socket.readyState !== WebSocket.OPEN || !text) {
    return;
  }

  sendButton.disabled = true;
  socket.send(JSON.stringify({ text }));
  messageInput.value = "";
  autoresizeComposer(true);
  messageInput.focus();
  sendButton.disabled = false;
  unreadCount = 0;
  scrollMessagesToBottom(true);
  updateJumpToBottomButton();
}

function appendMessage(message) {
  const shouldFollow = isNearBottom();
  const item = document.createElement("li");
  item.className = `message-item ${message.type === "system" ? "system" : ""}`;

  if (message.type === "system") {
    item.textContent = `${formatTime(message.sent_at)} ${message.text}`;
  } else {
    const meta = document.createElement("div");
    meta.className = "message-meta";
    meta.innerHTML = `<strong>${escapeHtml(message.name)}</strong>`;

    const body = document.createElement("p");
    body.className = "message-text";
    body.textContent = message.text;

    item.append(meta, body);
  }

  messageList.append(item);
  if (shouldFollow) {
    unreadCount = 0;
    scrollMessagesToBottom();
    updateJumpToBottomButton();
    return;
  }

  if (!isScrollable()) {
    unreadCount = 0;
    updateJumpToBottomButton();
    return;
  }

  unreadCount += 1;
  updateJumpToBottomButton();
}

function setStatus(text, isOnline) {
  connectionStatus.textContent = text;
  connectionStatus.classList.toggle("online", isOnline);
}

function autoresizeComposer(reset = false) {
  if (!messageInput) {
    return;
  }

  messageInput.style.height = "auto";
  const nextHeight = reset ? defaultComposerHeight : Math.min(messageInput.scrollHeight, 144);
  messageInput.style.height = `${nextHeight}px`;
}

function isNearBottom() {
  if (!isScrollable()) {
    return true;
  }

  const distanceFromBottom = messageList.scrollHeight - messageList.scrollTop - messageList.clientHeight;
  return distanceFromBottom <= autoScrollThreshold;
}

function isScrollable() {
  return messageList.scrollHeight > messageList.clientHeight + autoScrollThreshold;
}

function scrollMessagesToBottom(smooth = false) {
  messageList.scrollTo({
    top: messageList.scrollHeight,
    behavior: smooth ? "smooth" : "auto",
  });
}

function updateJumpToBottomButton() {
  const shouldShow = isScrollable() && !isNearBottom();
  const hasUnread = shouldShow && unreadCount > 0;
  jumpToBottomButton.classList.toggle("hidden", !shouldShow);
  jumpToBottomBadge.classList.toggle("hidden", !hasUnread);
  jumpToBottomBadge.textContent = String(unreadCount);
  jumpToBottomLabel.textContent = "new messages";
}

function resetJumpToBottom() {
  unreadCount = 0;
  updateJumpToBottomButton();
}

function formatTime(timestamp) {
  const date = new Date(timestamp);
  return new Intl.DateTimeFormat(undefined, {
    hour: "2-digit",
    minute: "2-digit",
  }).format(date);
}

function escapeHtml(text) {
  return text
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}
