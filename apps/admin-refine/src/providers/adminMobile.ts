// The native bridge is exposed by the admin APK only to the exact HTTPS
// admin origin and rejects messages from iframes. Ordinary browsers retain
// the existing download and print flows.
type NativeReply = { ok: boolean; message: string };
type NativeBridge = {
  postMessage: (message: string) => void;
  onmessage: ((event: MessageEvent<string>) => void) | null;
};
function nativeBridge(): NativeBridge | undefined {
  if (window.location.origin !== "https://admin.maxxpixels.com") return undefined;
  return (window as Window & { MaxxAdminNative?: NativeBridge }).MaxxAdminNative;
}
export function isAdminMobile(): boolean { return Boolean(nativeBridge()); }
let pending = false;

function sendNative(payload: object): Promise<void> {
  const bridge = nativeBridge();
  if (!bridge) return Promise.reject(new Error("Admin app bridge is unavailable."));
  if (pending) return Promise.reject(new Error("Another export is in progress."));
  pending = true;
  return new Promise((resolve, reject) => {
    const finish = () => { pending = false; bridge.onmessage = null; window.clearTimeout(timer); };
    // Android replies when the document picker is cancelled or writing finishes.
    const timer = window.setTimeout(() => { finish(); reject(new Error("Native action timed out. Check your saved files before retrying.")); }, 5 * 60 * 1000);
    bridge.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data) as NativeReply;
        finish();
        if (data.ok) resolve();
        else reject(new Error(data.message || "The native action failed."));
      } catch { finish(); reject(new Error("Invalid response from the Admin app.")); }
    };
    try { bridge.postMessage(JSON.stringify(payload)); }
    catch (err) { finish(); reject(err); }
  });
}

export async function saveAdminReport(blob: Blob, filename: string): Promise<void> {
  if (!nativeBridge()) {
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
    window.setTimeout(() => URL.revokeObjectURL(url), 1000);
    return;
  }
  if (blob.size > 16 * 1024 * 1024) throw new Error("For exports larger than 16 MB, open Admin in your browser.");
  const data = await new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onerror = () => reject(new Error("Could not read export."));
    reader.onload = () => resolve(String(reader.result).split(",", 2)[1] || "");
    reader.readAsDataURL(blob);
  });
  const mime = filename.endsWith(".xlsx")
    ? "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" : "text/csv";
  await sendNative({ action: "save", name: filename, mime, data });
}

export async function printAdminReport(html: string): Promise<boolean> {
  if (!nativeBridge()) return false;
  await sendNative({ action: "print", html });
  return true;
}

export async function openAdminInBrowser(): Promise<boolean> {
  if (!nativeBridge()) return false;
  await sendNative({ action: "openBrowser" });
  return true;
}
