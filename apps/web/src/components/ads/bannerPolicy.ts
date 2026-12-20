function validSlot(value?: string): string | undefined {
  const trimmed = value?.trim();
  return trimmed && /^\d{10}$/.test(trimmed) ? trimmed : undefined;
}

export function resolveBannerSlot(placementSlot?: string, defaultSlot?: string): string | undefined {
  return validSlot(placementSlot) ?? validSlot(defaultSlot);
}

export function shouldReportBanner(status: string | null, visible: boolean, reported: boolean): boolean {
  return status === 'filled' && visible && !reported;
}
