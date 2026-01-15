// A tiny WS client with auto-reconnect + send helper
export function createWsClient(url, {
  onOpen,
  onClose,
  onError,
  onMessage,
  reconnect = true,
  reconnectDelayMs = 1000,
} = {}) {
  let ws = null;
  let reconnectTimer = null;

  const connect = () => {
    ws = new WebSocket(url);

    ws.addEventListener("open", (e) => onOpen?.(e));
    ws.addEventListener("message", (e) => onMessage?.(e));
    ws.addEventListener("error", (e) => onError?.(e));
    ws.addEventListener("close", (e) => {
      onClose?.(e);
      if (reconnect) {
        clearTimeout(reconnectTimer);
        reconnectTimer = setTimeout(connect, reconnectDelayMs);
      }
    });
  };

  const sendJson = (obj) => {
    const data = JSON.stringify(obj);
    if (ws?.readyState === WebSocket.OPEN) ws.send(data);
    else console.warn("WS not open; message not sent:", obj);
  };

  const close = () => {
    reconnect = false;
    clearTimeout(reconnectTimer);
    ws?.close();
  };

  connect();
  return { sendJson, close };
}
