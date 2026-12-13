import { apiRequest } from "./api";

interface VideoUploadTicket {
  libraryId: string;
  videoId: string;
  hlsUrl: string;
  authorizationSignature: string;
  authorizationExpire: number;
}

const endpoint = "https://video.bunnycdn.com/tusupload";
const uploadOrigin = new URL(endpoint).origin;

export async function uploadVideo(
  file: File,
  onProgress: (percent: number) => void,
  signal: AbortSignal,
  title = file.name.replace(/\.[^.]+$/, "") || file.name,
): Promise<VideoUploadTicket> {
  if (file.size === 0) throw new Error("Choose a video file with content.");
  const { DetailedError, Upload } = await import("tus-js-client");
  signal.throwIfAborted();
  let ticket: VideoUploadTicket;
  try {
    ticket = await apiRequest<VideoUploadTicket>(`/storage/direct-upload-token?${new URLSearchParams({ title })}`, {
      method: "POST",
      signal: AbortSignal.any([signal, AbortSignal.timeout(15_000)]),
    });
  } catch (error) {
    if (error instanceof DOMException && error.name === "TimeoutError") {
      throw new Error("Video upload setup timed out. Please try again.");
    }
    throw error;
  }
  if (!ticket?.videoId || !ticket.libraryId || !ticket.authorizationSignature || !ticket.authorizationExpire || !ticket.hlsUrl) {
    throw new Error("The server did not return a video upload link.");
  }
  signal.throwIfAborted();
  await new Promise<void>((resolve, reject) => {
    const cancel = () => {
      void upload.abort().catch(() => {});
      reject(signal.reason);
    };
    const cleanup = () => signal.removeEventListener("abort", cancel);
    const upload = new Upload(file, {
      endpoint,
      chunkSize: 5 * 1024 * 1024,
      retryDelays: [0, 1000, 3000],
      storeFingerprintForResuming: false,
      headers: {
        AuthorizationSignature: ticket.authorizationSignature,
        AuthorizationExpire: String(ticket.authorizationExpire),
        LibraryId: ticket.libraryId,
        VideoId: ticket.videoId,
      },
      metadata: { title, filetype: file.type || "video/mp4" },
      onBeforeRequest: (request) => {
        if (new URL(request.getURL(), endpoint).origin !== uploadOrigin) {
          throw new Error("Unexpected video upload destination.");
        }
        const xhr: XMLHttpRequest = request.getUnderlyingObject();
        xhr.timeout = 60_000;
        // tus-js-client's browser transport reports network errors through onerror.
        xhr.ontimeout = (event) => xhr.onerror?.call(xhr, event);
      },
      onProgress: (sent, total) => {
        if (total > 0) onProgress(Math.min(99, Math.floor((sent / total) * 100)));
      },
      onError: (error) => {
        cleanup();
        const status = error instanceof DetailedError ? error.originalResponse?.getStatus() : undefined;
        reject(new Error(status ? `Video upload failed (HTTP ${status}). Please try again.` : "The video upload was interrupted. Please try again."));
      },
      onSuccess: () => {
        cleanup();
        onProgress(100);
        resolve();
      },
    });
    signal.addEventListener("abort", cancel, { once: true });
    upload.start();
  });
  return ticket;
}
