'use client';

import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useState } from 'react';
import { initApiFromEnv } from '@/lib/api-init';
import { captureWebException } from '@/lib/sentry';
import { AnalyticsProvider } from './AnalyticsProvider';
import { OneSignalProvider } from './OneSignalProvider';
import { SentryProvider } from './SentryProvider';

import { ScreenSecurityGuard } from '@/components/security/ScreenSecurityGuard';

initApiFromEnv();

function shouldCaptureQueryError(error: unknown): boolean {
  if (!error || (error as { __sentryReported?: boolean }).__sentryReported) {
    return false;
  }
  const status = (error as { status?: number })?.status;
  if (status === 401 || status === 403 || status === 404 || status === 429) {
    return false;
  }
  return true;
}

export function AppProviders({ children }: { children: React.ReactNode }) {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        queryCache: new QueryCache({
          onError: (error, query) => {
            if (!shouldCaptureQueryError(error)) return;
            captureWebException(error, {
              tags: { source: 'react-query' },
              extra: { queryKey: query.queryKey },
            });
          },
        }),
        mutationCache: new MutationCache({
          onError: (error, _variables, _context, mutation) => {
            if (!shouldCaptureQueryError(error)) return;
            captureWebException(error, {
              tags: { source: 'react-query-mutation' },
              extra: { mutationKey: mutation.options.mutationKey },
            });
          },
        }),
        defaultOptions: {
          queries: {
            retry: (failureCount, error) => {
              const status = (error as { status?: number })?.status;
              if (status === 429 || status === 401 || status === 403) {
                return false;
              }
              return failureCount < 2;
            },
            staleTime: 60_000,
            refetchOnWindowFocus: false,
          },
        },
      }),
  );

  return (
    <QueryClientProvider client={queryClient}>
      <AnalyticsProvider>
        <SentryProvider />
        <OneSignalProvider />
        <ScreenSecurityGuard>
          {children}
        </ScreenSecurityGuard>
      </AnalyticsProvider>
    </QueryClientProvider>
  );
}
