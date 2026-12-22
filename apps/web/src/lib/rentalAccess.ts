interface RentalStatus {
  active: boolean;
  expiresAt: string | null;
}

export const rentalStatusKey = (userId: number | string | undefined, contentId: number, episodeId?: number) =>
  episodeId ? ['tvodRentalStatus', userId, contentId, episodeId] as const : ['tvodRentalStatus', userId, contentId] as const;

export async function getRentalStatus(contentId: number, authToken?: string, signal?: AbortSignal, episodeId?: number): Promise<RentalStatus> {
  const timeout = AbortSignal.timeout(15_000);
  const response = await fetch(`/api/v1/tvod/rental-status/${contentId}${episodeId ? `?episodeId=${episodeId}` : ''}`, {
    cache: 'no-store',
    credentials: 'same-origin',
    headers: authToken ? { Authorization: `Bearer ${authToken}` } : undefined,
    signal: signal ? AbortSignal.any([signal, timeout]) : timeout,
  });
  if (!response.ok) throw new Error('Unable to check your rental. Please try again.');
  const rental = await response.json() as RentalStatus;
  if (typeof rental?.active !== 'boolean') throw new Error('Unable to check your rental.');
  return rental;
}
