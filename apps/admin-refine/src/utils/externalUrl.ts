export function externalUrl(value: unknown): string | undefined {
  if (typeof value !== "string" || !/^https?:\/\//i.test(value.trim())) return;
  try {
    const url = new URL(value.trim());
    if (!["http:", "https:"].includes(url.protocol) || url.username || url.password) return;
    return url.href;
  } catch {
    return;
  }
}

export function producerDocumentUrl(value: unknown): string | undefined {
  if (typeof value !== "string") return;
  const trimmed = value.trim();
  const relative = /^\/(?![/\\])/.test(trimmed);
  const href = relative ? trimmed : externalUrl(trimmed);
  if (!href) return;

  const url = new URL(href, window.location.origin);
  if (url.origin === window.location.origin || url.hostname === "api.maxxpixels.com") {
    if (url.pathname.startsWith("/api/v1/admin/producers/documents/")) return url.pathname;
    const legacy = url.pathname.match(/^\/(?:api\/(?:v1\/)?)?(?:bunny|uploads|storage)\/((?:producer-kyc|producer-agreements)\/.+)$/i);
    if (legacy) return `/api/v1/admin/producers/documents/${legacy[1]}`;
  }
  return relative ? undefined : href;
}
